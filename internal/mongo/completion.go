package mongo

import (
	"sort"
	"strings"
)

type CompletionMode int

const (
	CompletionQuery CompletionMode = iota
	CompletionSort
	CompletionAggregation
)

// CompletionRequest describes the cursor context for a completion query.
// TextBefore is the full input text up to the cursor, Prefix is the already
// typed part of the current token (after any structural delimiters or opening
// quote), Quote is the quote character around the token when present, and
// HasClosingQuote reports whether a matching closing quote already follows the
// cursor.
type CompletionRequest struct {
	Mode            CompletionMode
	TextBefore      string
	Prefix          string
	Quote           byte
	HasClosingQuote bool
}

type Suggestion struct {
	Main       string
	InsertText string
	Secondary  string
}

type Completer struct {
	fields []FieldInfo
}

func NewCompleter(fields []FieldInfo) *Completer {
	copied := make([]FieldInfo, len(fields))
	copy(copied, fields)
	sortFieldInfos(copied)
	return &Completer{fields: copied}
}

type tokenKind int

const (
	tokWord tokenKind = iota
	tokString
	tokLBrace
	tokRBrace
	tokLBracket
	tokRBracket
	tokColon
	tokComma
)

type token struct {
	kind  tokenKind
	text  string
	quote byte
	open  bool
}

func tokenize(s string) []token {
	toks := make([]token, 0, 16)
	for i := 0; i < len(s); {
		c := s[i]
		switch c {
		case ' ', '\t', '\n', '\r':
			i++
		case '{':
			toks = append(toks, token{kind: tokLBrace})
			i++
		case '}':
			toks = append(toks, token{kind: tokRBrace})
			i++
		case '[':
			toks = append(toks, token{kind: tokLBracket})
			i++
		case ']':
			toks = append(toks, token{kind: tokRBracket})
			i++
		case ':':
			toks = append(toks, token{kind: tokColon})
			i++
		case ',':
			toks = append(toks, token{kind: tokComma})
			i++
		case '"', '\'':
			q := c
			i++
			var b strings.Builder
			closed := false
			for i < len(s) {
				ch := s[i]
				if ch == '\\' && i+1 < len(s) {
					b.WriteByte(s[i+1])
					i += 2
					continue
				}
				if ch == q {
					closed = true
					i++
					break
				}
				b.WriteByte(ch)
				i++
			}
			toks = append(toks, token{kind: tokString, text: b.String(), quote: q, open: !closed})
		default:
			start := i
			for i < len(s) {
				ch := s[i]
				if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' ||
					ch == '{' || ch == '}' || ch == '[' || ch == ']' ||
					ch == ':' || ch == ',' || ch == '"' || ch == '\'' {
					break
				}
				i++
			}
			if i == start {
				i++
				continue
			}
			toks = append(toks, token{kind: tokWord, text: s[start:i]})
		}
	}
	return toks
}

type objState int

const (
	stateExpectKey objState = iota
	stateAfterKey
	stateExpectValue
	stateInValue
)

type scanFrame struct {
	delim     byte
	state     objState
	lastKey   string
	path      []string
	keyOf     string
	parentArr bool
}

func cloneStrings(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	out := make([]string, len(s))
	copy(out, s)
	return out
}

func markParentValueDone(stack []scanFrame) {
	if len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.delim == '{' && top.state == stateExpectValue {
			top.state = stateInValue
		}
	}
}

func scanTokens(toks []token) []scanFrame {
	stack := make([]scanFrame, 0, 8)
	for _, tok := range toks {
		switch tok.kind {
		case tokLBrace:
			nf := scanFrame{delim: '{', state: stateExpectKey}
			if len(stack) == 0 {
				nf.path = nil
				nf.keyOf = ""
			} else {
				top := &stack[len(stack)-1]
				if top.delim == '{' {
					key := top.lastKey
					nf.keyOf = key
					if key == "" || strings.HasPrefix(key, "$") {
						nf.path = cloneStrings(top.path)
					} else {
						nf.path = append(cloneStrings(top.path), key)
					}
				} else {
					nf.keyOf = top.keyOf
					nf.path = cloneStrings(top.path)
					nf.parentArr = true
				}
			}
			stack = append(stack, nf)
		case tokLBracket:
			nf := scanFrame{delim: '['}
			if len(stack) == 0 {
				nf.path = nil
				nf.keyOf = ""
			} else {
				top := &stack[len(stack)-1]
				if top.delim == '{' {
					key := top.lastKey
					nf.keyOf = key
					if key == "" || strings.HasPrefix(key, "$") {
						nf.path = cloneStrings(top.path)
					} else {
						nf.path = append(cloneStrings(top.path), key)
					}
				} else {
					nf.keyOf = top.keyOf
					nf.path = cloneStrings(top.path)
					nf.parentArr = true
				}
			}
			stack = append(stack, nf)
		case tokRBrace:
			if len(stack) > 0 && stack[len(stack)-1].delim == '{' {
				stack = stack[:len(stack)-1]
				markParentValueDone(stack)
			}
		case tokRBracket:
			if len(stack) > 0 && stack[len(stack)-1].delim == '[' {
				stack = stack[:len(stack)-1]
				markParentValueDone(stack)
			}
		case tokColon:
			if n := len(stack); n > 0 && stack[n-1].delim == '{' && stack[n-1].state == stateAfterKey {
				stack[n-1].state = stateExpectValue
			}
		case tokComma:
			if n := len(stack); n > 0 && stack[n-1].delim == '{' {
				stack[n-1].state = stateExpectKey
				stack[n-1].lastKey = ""
			}
		case tokWord, tokString:
			if n := len(stack); n > 0 && stack[n-1].delim == '{' {
				top := &stack[n-1]
				switch top.state {
				case stateExpectKey:
					top.lastKey = tok.text
					top.state = stateAfterKey
				case stateExpectValue:
					top.state = stateInValue
				}
			}
		}
	}
	return stack
}

func (c *Completer) Complete(req CompletionRequest) []Suggestion {
	toks := tokenize(req.TextBefore)
	stack := scanTokens(toks)
	inString := len(toks) > 0 && toks[len(toks)-1].open

	var cands []candidate
	switch req.Mode {
	case CompletionSort:
		cands = c.completeSort(req, stack)
	case CompletionAggregation:
		cands = c.completeAggregation(req, stack, inString)
	default:
		cands = c.completeQueryWithStack(req, stack, inString)
	}
	return filterCandidates(cands, req.Prefix)
}

type candidate struct {
	Main       string
	InsertText string
	Secondary  string
	Match      string
}

func filterCandidates(cands []candidate, prefix string) []Suggestion {
	lowerPrefix := strings.ToLower(prefix)
	seen := make(map[string]bool, len(cands))
	out := make([]Suggestion, 0, len(cands))
	for _, cand := range cands {
		if lowerPrefix != "" && !strings.HasPrefix(strings.ToLower(cand.Match), lowerPrefix) {
			continue
		}
		if seen[cand.Main] {
			continue
		}
		seen[cand.Main] = true
		out = append(out, Suggestion{Main: cand.Main, InsertText: cand.InsertText, Secondary: cand.Secondary})
	}
	return out
}

func keywordCandidates(kws []MongoKeyword, req CompletionRequest) []candidate {
	if req.Quote != 0 {
		return nil
	}
	out := make([]candidate, 0, len(kws))
	for _, kw := range kws {
		out = append(out, candidate{
			Main:       kw.Display,
			InsertText: kw.InsertText,
			Secondary:  kw.Description,
			Match:      kw.Display,
		})
	}
	return out
}

func plainKeyInsert(name string, req CompletionRequest, suffix string) string {
	if req.Quote == 0 {
		return name + suffix
	}
	if req.HasClosingQuote {
		return name
	}
	return name + string(req.Quote) + suffix
}

func plainKeyCandidates(kws []MongoKeyword, req CompletionRequest) []candidate {
	out := make([]candidate, 0, len(kws))
	for _, kw := range kws {
		suffix := ": "
		if strings.HasPrefix(kw.InsertText, kw.Display) {
			suffix = kw.InsertText[len(kw.Display):]
		}
		out = append(out, candidate{
			Main:       kw.Display,
			InsertText: plainKeyInsert(kw.Display, req, suffix),
			Secondary:  kw.Description,
			Match:      kw.Display,
		})
	}
	return out
}

func refInsert(name string, req CompletionRequest) string {
	if req.Quote == 0 {
		return `"` + name + `"`
	}
	if req.HasClosingQuote {
		return name
	}
	return name + string(req.Quote)
}

func (c *Completer) fieldCandidates(scope []string, req CompletionRequest, sortSnippet bool) []candidate {
	out := make([]candidate, 0, len(c.fields))
	if len(scope) == 0 {
		for _, f := range c.fields {
			insert := plainKeyInsert(f.Path, req, "")
			if sortSnippet {
				insert = plainKeyInsert(f.Path, req, ": <$0>")
			}
			out = append(out, candidate{
				Main:       f.Path,
				InsertText: insert,
				Secondary:  f.TypeLabel(),
				Match:      f.Path,
			})
		}
		return out
	}

	prefix := strings.Join(scope, ".") + "."
	type childInfo struct {
		name2   string
		typeLbl string
	}
	byName := make(map[string]string)
	for _, f := range c.fields {
		if !strings.HasPrefix(f.Path, prefix) {
			continue
		}
		rest := f.Path[len(prefix):]
		if rest == "" {
			continue
		}
		child := rest
		if idx := strings.IndexByte(rest, '.'); idx >= 0 {
			child = rest[:idx]
		}
		if _, exists := byName[child]; !exists {
			byName[child] = f.TypeLabel()
		}
	}
	children := make([]childInfo, 0, len(byName))
	for name, typeLbl := range byName {
		children = append(children, childInfo{name2: name, typeLbl: typeLbl})
	}
	sort.Slice(children, func(i, j int) bool {
		li := strings.ToLower(children[i].name2)
		lj := strings.ToLower(children[j].name2)
		if li != lj {
			return li < lj
		}
		return children[i].name2 < children[j].name2
	})
	for _, ch := range children {
		insert := plainKeyInsert(ch.name2, req, "")
		if sortSnippet {
			insert = plainKeyInsert(ch.name2, req, ": <$0>")
		}
		out = append(out, candidate{
			Main:       ch.name2,
			InsertText: insert,
			Secondary:  ch.typeLbl,
			Match:      ch.name2,
		})
	}
	return out
}

func (c *Completer) quotedFieldCandidates(req CompletionRequest) []candidate {
	out := make([]candidate, 0, len(c.fields))
	for _, f := range c.fields {
		var insert string
		if req.Quote != 0 {
			insert = f.Path
			if !req.HasClosingQuote {
				insert += string(req.Quote)
			}
		} else {
			insert = `"` + f.Path + `"`
		}
		out = append(out, candidate{
			Main:       f.Path,
			InsertText: insert,
			Secondary:  f.TypeLabel(),
			Match:      f.Path,
		})
	}
	return out
}

func (c *Completer) fieldRefCandidates(req CompletionRequest, force bool) []candidate {
	if !force && req.Quote == 0 && !strings.HasPrefix(req.Prefix, "$") {
		return nil
	}
	out := make([]candidate, 0, len(c.fields))
	for _, f := range c.fields {
		name := "$" + f.Path
		out = append(out, candidate{
			Main:       name,
			InsertText: refInsert(name, req),
			Secondary:  f.TypeLabel(),
			Match:      name,
		})
	}
	return out
}

func (c *Completer) systemVarCandidates(req CompletionRequest) []candidate {
	out := make([]candidate, 0, len(systemVariableKeywords))
	for _, kw := range systemVariableKeywords {
		out = append(out, candidate{
			Main:       kw.Display,
			InsertText: refInsert(kw.Display, req),
			Secondary:  kw.Description,
			Match:      kw.Display,
		})
	}
	return out
}

func (c *Completer) exprValueCandidates(req CompletionRequest) []candidate {
	if req.Quote == 0 && !strings.HasPrefix(req.Prefix, "$") {
		return nil
	}
	cands := c.fieldRefCandidates(req, false)
	cands = append(cands, c.systemVarCandidates(req)...)
	return cands
}

func (c *Completer) queryValueCandidates(req CompletionRequest) []candidate {
	if req.Quote != 0 {
		return nil
	}
	kws := make([]MongoKeyword, 0, 1+len(bsonTypes)+len(queryLiteralKeywords))
	kws = append(kws, objectID)
	kws = append(kws, bsonTypes...)
	kws = append(kws, queryLiteralKeywords...)
	return keywordCandidates(kws, req)
}

func (c *Completer) queryOperatorValueCandidates(op string, req CompletionRequest) []candidate {
	if req.Quote != 0 {
		return nil
	}
	switch op {
	case "$type":
		return keywordCandidates(bsonTypeAliasKeywords, req)
	case "$exists":
		return keywordCandidates([]MongoKeyword{
			{Display: "true", InsertText: "true", Description: "字段存在"},
			{Display: "false", InsertText: "false", Description: "字段不存在"},
		}, req)
	case "$in", "$nin", "$all", "$size", "$mod", "$regex", "$options", "$regexWithOptions":
		return nil
	default:
		return c.queryValueCandidates(req)
	}
}

type queryObjRole int

const (
	qRoleRoot queryObjRole = iota
	qRoleField
	qRoleElemMatch
	qRoleExpr
)

func classifyQueryObject(stack []scanFrame) (queryObjRole, []string) {
	n := len(stack)
	if n == 0 {
		return qRoleRoot, nil
	}
	top := stack[n-1]
	if top.delim != '{' {
		return qRoleRoot, top.path
	}
	if n == 1 {
		return qRoleRoot, top.path
	}
	parent := stack[n-2]
	if parent.delim == '[' {
		switch top.keyOf {
		case "$expr":
			return qRoleExpr, top.path
		case "$and", "$or", "$nor":
			return qRoleRoot, top.path
		default:
			if strings.HasPrefix(top.keyOf, "$") {
				return qRoleField, top.path
			}
			return qRoleRoot, top.path
		}
	}
	switch top.keyOf {
	case "$expr":
		return qRoleExpr, top.path
	case "$and", "$or", "$nor":
		return qRoleRoot, top.path
	case "$elemMatch":
		return qRoleElemMatch, top.path
	default:
		if strings.HasPrefix(top.keyOf, "$") {
			return qRoleField, top.path
		}
		return qRoleField, top.path
	}
}

func (c *Completer) completeQueryWithStack(req CompletionRequest, stack []scanFrame, inString bool) []candidate {
	if len(stack) == 0 {
		return nil
	}
	top := stack[len(stack)-1]
	if top.delim == '[' {
		if arrayInQueryExpr(stack) {
			return c.exprValueCandidates(req)
		}
		if req.Quote != 0 {
			return nil
		}
		switch top.keyOf {
		case "$and", "$or", "$nor":
			return nil
		default:
			return c.queryValueCandidates(req)
		}
	}
	if top.delim != '{' {
		return nil
	}

	isKey := top.state == stateExpectKey || top.state == stateAfterKey
	role, scope := classifyQueryObject(stack)
	if isKey {
		switch role {
		case qRoleRoot:
			if req.Quote != 0 {
				return c.fieldCandidates(scope, req, false)
			}
			cands := c.fieldCandidates(scope, req, false)
			cands = append(cands, keywordCandidates(pickKeywords(
				"$and", "$or", "$nor", "$expr", "$text", "$where", "$jsonSchema", "$comment"), req)...)
			return cands
		case qRoleElemMatch:
			cands := c.fieldCandidates(scope, req, false)
			if req.Quote != 0 {
				return cands
			}
			cands = append(cands, keywordCandidates(pickKeywords(
				"$and", "$or", "$nor", "$expr", "$text", "$where", "$jsonSchema", "$comment"), req)...)
			cands = append(cands, keywordCandidates(queryFieldOperatorKeywords(), req)...)
			return cands
		case qRoleField:
			cands := c.fieldCandidates(scope, req, false)
			if req.Quote != 0 {
				return cands
			}
			cands = append(cands, keywordCandidates(queryFieldOperatorKeywords(), req)...)
			return cands
		case qRoleExpr:
			if req.Quote != 0 {
				return nil
			}
			return keywordCandidates(aggregationExpressionOperators, req)
		}
	}

	switch role {
	case qRoleExpr:
		return c.exprValueCandidates(req)
	case qRoleRoot:
		if strings.HasPrefix(top.lastKey, "$") {
			return nil
		}
		return c.queryValueCandidates(req)
	case qRoleElemMatch:
		if strings.HasPrefix(top.lastKey, "$") {
			return c.queryOperatorValueCandidates(top.lastKey, req)
		}
		return c.queryValueCandidates(req)
	case qRoleField:
		if strings.HasPrefix(top.lastKey, "$") {
			return c.queryOperatorValueCandidates(top.lastKey, req)
		}
		return c.queryValueCandidates(req)
	}
	return nil
}

func arrayInQueryExpr(stack []scanFrame) bool {
	for _, f := range stack {
		if f.delim == '{' && f.keyOf == "$expr" {
			return true
		}
	}
	return false
}

func (c *Completer) completeSort(req CompletionRequest, stack []scanFrame) []candidate {
	if len(stack) == 0 {
		return nil
	}
	top := stack[len(stack)-1]
	if top.delim != '{' {
		return nil
	}
	switch top.state {
	case stateExpectKey, stateAfterKey:
		return c.fieldCandidates(nil, req, true)
	case stateExpectValue, stateInValue:
		if req.Quote != 0 {
			return nil
		}
		return []candidate{
			{Main: "1", InsertText: "1", Secondary: "升序", Match: "1"},
			{Main: "-1", InsertText: "-1", Secondary: "降序", Match: "-1"},
		}
	}
	return nil
}

func stageOperatorKeywords() []MongoKeyword {
	out := make([]MongoKeyword, 0, len(aggregationPipelineOperators))
	for _, kw := range aggregationPipelineOperators {
		if kw.Display == "$lookupPipeline" {
			continue
		}
		out = append(out, kw)
	}
	return out
}

var stageOperatorSet = func() map[string]bool {
	set := make(map[string]bool)
	for _, kw := range aggregationPipelineOperators {
		if kw.Display == "$lookupPipeline" {
			continue
		}
		set[kw.Display] = true
	}
	return set
}()

func isStageWrapperFrame(stack []scanFrame, idx int) bool {
	if idx < 0 || idx >= len(stack) {
		return false
	}
	f := stack[idx]
	if f.delim != '{' {
		return false
	}
	if idx == 0 {
		return f.keyOf == ""
	}
	if idx < 2 || stack[idx-1].delim != '[' {
		return false
	}
	parent := stack[idx-2]
	if parent.delim != '{' {
		return false
	}
	if parent.keyOf != "$facet" && parent.keyOf != "$lookup" {
		return false
	}
	return f.keyOf == stack[idx-1].keyOf && !strings.HasPrefix(f.keyOf, "$")
}

func effectiveStage(stack []scanFrame) string {
	for i := len(stack) - 1; i >= 1; i-- {
		if stageOperatorSet[stack[i].keyOf] {
			return stack[i].keyOf
		}
	}
	return ""
}

func findStageFrame(stack []scanFrame, stage string) int {
	for i := len(stack) - 1; i >= 1; i-- {
		if stack[i].keyOf == stage {
			return i
		}
	}
	return -1
}

func queryStackFromRoot(stack []scanFrame, rootIdx int) []scanFrame {
	if rootIdx < 0 || rootIdx >= len(stack) {
		return nil
	}
	basePath := stack[rootIdx].path
	out := make([]scanFrame, 0, len(stack)-rootIdx)
	for i := rootIdx; i < len(stack); i++ {
		f := stack[i]
		if i == rootIdx {
			f.keyOf = ""
			f.path = nil
		} else {
			f.path = stripPathPrefix(f.path, basePath)
		}
		out = append(out, f)
	}
	return out
}

func stripPathPrefix(path, prefix []string) []string {
	if len(prefix) == 0 {
		return cloneStrings(path)
	}
	if len(path) >= len(prefix) {
		match := true
		for i := range prefix {
			if path[i] != prefix[i] {
				match = false
				break
			}
		}
		if match {
			return cloneStrings(path[len(prefix):])
		}
	}
	return cloneStrings(path)
}

func (c *Completer) completeAggregation(req CompletionRequest, stack []scanFrame, inString bool) []candidate {
	if len(stack) == 0 {
		return nil
	}
	topIdx := len(stack) - 1
	top := stack[topIdx]

	if isStageWrapperFrame(stack, topIdx) {
		if top.delim == '{' && (top.state == stateExpectKey || top.state == stateAfterKey) {
			if req.Quote != 0 {
				return nil
			}
			return keywordCandidates(stageOperatorKeywords(), req)
		}
		// Root stage wrapper whose value is not an object/array yet (e.g. $unwind: "$items").
		if topIdx == 0 && top.delim == '{' && stageOperatorSet[top.lastKey] {
			return c.stageValueCandidates(top.lastKey, req)
		}
		return nil
	}

	stage := effectiveStage(stack)
	if stage == "" {
		return nil
	}
	bodyIdx := findStageFrame(stack, stage)
	if bodyIdx < 0 {
		return nil
	}

	switch stage {
	case "$match":
		return c.completeQueryWithStack(req, queryStackFromRoot(stack, bodyIdx), inString)
	case "$sort":
		return c.completeSort(req, stack)
	case "$project", "$addFields", "$set":
		return c.completeProjectStage(req, stack, bodyIdx, stage)
	case "$group":
		return c.completeGroupStage(req, stack, bodyIdx)
	case "$lookup":
		return c.completeLookupStage(req, stack, bodyIdx)
	case "$unwind":
		return c.completeUnwindStage(req, stack, bodyIdx)
	case "$replaceRoot":
		return c.completeSpecExprStage(req, stack, bodyIdx, stageSpecKeys["$replaceRoot"], map[string]bool{"newRoot": true})
	case "$graphLookup":
		return c.completeGraphLookupStage(req, stack, bodyIdx)
	case "$geoNear":
		return c.completeGeoNearStage(req, stack, bodyIdx)
	case "$bucket", "$bucketAuto":
		return c.completeBucketStage(req, stack, bodyIdx)
	case "$replaceWith", "$redact", "$sortByCount":
		return c.completeExprBodyStage(req, stack, bodyIdx)
	case "$unset":
		return c.completeUnsetStage(req, stack, bodyIdx)
	case "$sample", "$merge", "$count", "$out", "$limit", "$skip", "$facet",
		"$collStats", "$indexStats", "$planCacheStats", "$listSessions", "$listLocalSessions":
		return c.completeSimpleSpecStage(req, stack, bodyIdx, stage)
	default:
		return nil
	}
}

func (c *Completer) stageValueCandidates(stage string, req CompletionRequest) []candidate {
	switch stage {
	case "$unwind":
		return c.fieldRefCandidates(req, true)
	case "$unset":
		return c.quotedFieldCandidates(req)
	case "$replaceWith", "$redact", "$sortByCount":
		return c.fieldRefCandidates(req, true)
	default:
		return nil
	}
}

func (c *Completer) completeProjectStage(req CompletionRequest, stack []scanFrame, bodyIdx int, stage string) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if top.delim == '[' {
		return c.exprValueCandidates(req)
	}
	if top.delim != '{' {
		return nil
	}
	if topIdx == bodyIdx {
		if top.state == stateExpectKey || top.state == stateAfterKey {
			return c.fieldCandidates(nil, req, false)
		}
		cands := c.exprValueCandidates(req)
		if stage == "$project" && req.Quote == 0 {
			cands = append(cands,
				candidate{Main: "1", InsertText: "1", Secondary: "包含字段", Match: "1"},
				candidate{Main: "0", InsertText: "0", Secondary: "排除字段", Match: "0"},
			)
		}
		return cands
	}
	return c.completeExprZone(req, stack)
}

func accumulatorTemplateCandidates() []candidate {
	out := make([]candidate, 0, len(accumulationOperators))
	for _, kw := range accumulationOperators {
		out = append(out, candidate{
			Main:       kw.Display,
			InsertText: "{ " + kw.InsertText + "<$0> }",
			Secondary:  kw.Description,
			Match:      kw.Display,
		})
	}
	return out
}

func (c *Completer) completeGroupStage(req CompletionRequest, stack []scanFrame, bodyIdx int) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if top.delim == '[' {
		return c.exprValueCandidates(req)
	}
	if top.delim != '{' {
		return nil
	}
	isKey := top.state == stateExpectKey || top.state == stateAfterKey
	if topIdx == bodyIdx {
		if isKey {
			cands := []candidate{{
				Main:       "_id",
				InsertText: plainKeyInsert("_id", req, ": "),
				Secondary:  "分组键",
				Match:      "_id",
			}}
			cands = append(cands, c.fieldCandidates(nil, req, false)...)
			return cands
		}
		if top.lastKey == "_id" {
			return c.exprValueCandidates(req)
		}
		if req.Quote != 0 {
			return nil
		}
		return accumulatorTemplateCandidates()
	}
	if topIdx == bodyIdx+1 && top.keyOf != "" && !strings.HasPrefix(top.keyOf, "$") && top.keyOf != "_id" {
		if isKey {
			if req.Quote != 0 {
				return nil
			}
			return keywordCandidates(accumulationOperators, req)
		}
		return c.exprValueCandidates(req)
	}
	return c.completeExprZone(req, stack)
}

func (c *Completer) completeLookupStage(req CompletionRequest, stack []scanFrame, bodyIdx int) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if topIdx == bodyIdx {
		if top.delim != '{' {
			return nil
		}
		if top.state == stateExpectKey || top.state == stateAfterKey {
			return plainKeyCandidates(stageSpecKeys["$lookup"], req)
		}
		switch top.lastKey {
		case "localField", "foreignField":
			return c.quotedFieldCandidates(req)
		default:
			return nil
		}
	}
	if topIdx == bodyIdx+1 && stack[topIdx].delim == '{' && stack[topIdx].keyOf == "let" {
		if top.state == stateExpectKey || top.state == stateAfterKey {
			return nil
		}
		return c.exprValueCandidates(req)
	}
	if len(stack) > bodyIdx+1 && stack[bodyIdx+1].keyOf == "let" {
		if top.delim == '[' {
			return c.exprValueCandidates(req)
		}
		if top.delim == '{' && topIdx > bodyIdx+1 {
			return c.completeExprZone(req, stack)
		}
	}
	return nil
}

func (c *Completer) completeUnwindStage(req CompletionRequest, stack []scanFrame, bodyIdx int) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if topIdx != bodyIdx || top.delim != '{' {
		return nil
	}
	if top.state == stateExpectKey || top.state == stateAfterKey {
		return plainKeyCandidates(stageSpecKeys["$unwind"], req)
	}
	switch top.lastKey {
	case "path":
		return c.fieldRefCandidates(req, true)
	case "preserveNullAndEmptyArrays":
		return keywordCandidates([]MongoKeyword{
			{Display: "true", InsertText: "true", Description: "保留"},
			{Display: "false", InsertText: "false", Description: "不保留"},
		}, req)
	default:
		return nil
	}
}

func (c *Completer) completeSpecExprStage(req CompletionRequest, stack []scanFrame, bodyIdx int, keys []MongoKeyword, exprValueKeys map[string]bool) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if topIdx == bodyIdx {
		if top.delim != '{' {
			return nil
		}
		if top.state == stateExpectKey || top.state == stateAfterKey {
			return plainKeyCandidates(keys, req)
		}
		if exprValueKeys[top.lastKey] {
			return c.exprValueCandidates(req)
		}
		return nil
	}
	return c.completeExprZone(req, stack)
}

func (c *Completer) completeGraphLookupStage(req CompletionRequest, stack []scanFrame, bodyIdx int) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if topIdx == bodyIdx {
		if top.delim != '{' {
			return nil
		}
		if top.state == stateExpectKey || top.state == stateAfterKey {
			return plainKeyCandidates(stageSpecKeys["$graphLookup"], req)
		}
		switch top.lastKey {
		case "connectFromField", "connectToField":
			return c.quotedFieldCandidates(req)
		case "startWith":
			return c.fieldRefCandidates(req, true)
		default:
			return nil
		}
	}
	for i := bodyIdx + 1; i < len(stack); i++ {
		if stack[i].delim == '{' && stack[i].keyOf == "restrictSearchWithMatch" {
			return c.completeQueryWithStack(req, queryStackFromRoot(stack, i), false)
		}
	}
	return nil
}

func (c *Completer) completeGeoNearStage(req CompletionRequest, stack []scanFrame, bodyIdx int) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if topIdx == bodyIdx {
		if top.delim != '{' {
			return nil
		}
		if top.state == stateExpectKey || top.state == stateAfterKey {
			return plainKeyCandidates(stageSpecKeys["$geoNear"], req)
		}
		return nil
	}
	if len(stack) > bodyIdx+1 && stack[bodyIdx+1].delim == '{' && stack[bodyIdx+1].keyOf == "query" {
		return c.completeQueryWithStack(req, queryStackFromRoot(stack, bodyIdx+1), false)
	}
	return nil
}

func (c *Completer) completeBucketStage(req CompletionRequest, stack []scanFrame, bodyIdx int) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	stageName := ""
	if bodyIdx >= 0 && bodyIdx < len(stack) && stack[bodyIdx].keyOf == "$bucketAuto" {
		stageName = "$bucketAuto"
	} else {
		stageName = "$bucket"
	}
	if topIdx == bodyIdx {
		if top.delim != '{' {
			return nil
		}
		if top.state == stateExpectKey || top.state == stateAfterKey {
			return plainKeyCandidates(stageSpecKeys[stageName], req)
		}
		if top.lastKey == "groupBy" {
			return c.fieldRefCandidates(req, true)
		}
		return nil
	}
	if top.delim == '[' {
		return nil
	}
	if top.delim != '{' {
		return nil
	}
	isKey := top.state == stateExpectKey || top.state == stateAfterKey
	if topIdx == bodyIdx+1 && top.keyOf == "output" {
		return nil
	}
	if topIdx == bodyIdx+2 && stack[bodyIdx+1].keyOf == "output" {
		if isKey {
			if req.Quote != 0 {
				return nil
			}
			return keywordCandidates(accumulationOperators, req)
		}
		return c.exprValueCandidates(req)
	}
	if len(stack) > bodyIdx+1 && stack[bodyIdx+1].keyOf == "output" {
		return c.completeExprZone(req, stack)
	}
	return nil
}

func (c *Completer) completeExprBodyStage(req CompletionRequest, stack []scanFrame, bodyIdx int) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if topIdx == bodyIdx {
		if top.delim == '[' {
			return c.exprValueCandidates(req)
		}
		if top.delim != '{' {
			return nil
		}
		if top.state == stateExpectKey || top.state == stateAfterKey {
			if req.Quote != 0 {
				return nil
			}
			return keywordCandidates(aggregationExpressionOperators, req)
		}
		return c.exprValueCandidates(req)
	}
	if top.delim == '[' {
		return c.exprValueCandidates(req)
	}
	return c.completeExprZone(req, stack)
}

func (c *Completer) completeUnsetStage(req CompletionRequest, stack []scanFrame, bodyIdx int) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if topIdx == bodyIdx && top.delim == '[' {
		return c.quotedFieldCandidates(req)
	}
	return nil
}

func (c *Completer) completeSimpleSpecStage(req CompletionRequest, stack []scanFrame, bodyIdx int, stage string) []candidate {
	topIdx := len(stack) - 1
	top := stack[topIdx]
	if topIdx == bodyIdx && top.delim == '{' {
		if top.state == stateExpectKey || top.state == stateAfterKey {
			if keys, ok := stageSpecKeys[stage]; ok {
				return plainKeyCandidates(keys, req)
			}
		}
	}
	return nil
}

func (c *Completer) completeExprZone(req CompletionRequest, stack []scanFrame) []candidate {
	if len(stack) == 0 {
		return nil
	}
	top := stack[len(stack)-1]
	if top.delim == '[' {
		return c.exprValueCandidates(req)
	}
	if top.delim != '{' {
		return nil
	}
	if top.state == stateExpectKey || top.state == stateAfterKey {
		if args, ok := operatorArgKeys[top.keyOf]; ok {
			return plainKeyCandidates(args, req)
		}
		if req.Quote != 0 {
			return nil
		}
		return keywordCandidates(aggregationExpressionOperators, req)
	}
	return c.exprValueCandidates(req)
}

var keywordIndex = func() map[string]MongoKeyword {
	idx := make(map[string]MongoKeyword)
	add := func(kws []MongoKeyword) {
		for _, kw := range kws {
			if _, exists := idx[kw.Display]; !exists {
				idx[kw.Display] = kw
			}
		}
	}
	add(getMongoOperators())
	add(extraQueryOperators)
	add(queryLiteralKeywords)
	add(aggregationExpressionOperators)
	add(accumulationOperators)
	add(systemVariableKeywords)
	add(bsonTypeAliasKeywords)
	return idx
}()

func pickKeywords(names ...string) []MongoKeyword {
	out := make([]MongoKeyword, 0, len(names))
	for _, name := range names {
		if kw, ok := keywordIndex[name]; ok {
			out = append(out, kw)
		}
	}
	return out
}

func queryFieldOperatorKeywords() []MongoKeyword {
	return pickKeywords(
		"$eq", "$ne", "$gt", "$gte", "$lt", "$lte", "$in", "$nin",
		"$exists", "$type",
		"$regex", "$regexWithOptions", "$options", "$mod",
		"$not",
		"$all", "$elemMatch", "$size",
		"$bitsAllClear", "$bitsAllSet", "$bitsAnyClear", "$bitsAnySet",
		"$geoWithin", "$geoIntersects", "$near", "$nearSphere",
		"$maxDistance", "$minDistance", "$geometry", "$box", "$center", "$centerSphere", "$polygon",
	)
}
