package mongo

import (
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestFieldsFromDocuments(t *testing.T) {
	docs := []primitive.M{
		{
			"_id":     primitive.NewObjectID(),
			"orderNo": "A1",
			"status":  "paid",
			"amount":  int32(10),
			"items": primitive.A{
				primitive.M{"sku": "S1", "qty": int32(2)},
				primitive.M{"sku": "S2", "qty": int32(1)},
			},
			"address": primitive.M{
				"city": "SH",
				"geo":  primitive.M{"lat": 1.0},
			},
			"tags": primitive.A{"a", "b"},
		},
		{
			"orderNo": "A2",
			"status":  "new",
			"amount":  int64(20),
			"items": primitive.A{
				primitive.M{"sku": "S3", "qty": int32(3)},
			},
			"extra": nil,
		},
	}
	fields := FieldsFromDocuments(docs)
	byPath := make(map[string]FieldInfo, len(fields))
	for _, f := range fields {
		byPath[f.Path] = f
	}

	for _, want := range []string{"_id", "orderNo", "status", "amount", "items", "items.sku", "items.qty", "address", "address.city", "address.geo", "address.geo.lat", "tags", "extra"} {
		if _, ok := byPath[want]; !ok {
			t.Errorf("missing field %q; got %v", want, FieldPaths(fields))
		}
	}
	if got := byPath["items"].TypeLabel(); !strings.HasPrefix(got, "array<object>") {
		t.Errorf("items type = %q, want array<object>", got)
	}
	if got := byPath["tags"].TypeLabel(); got != "array<string>" {
		t.Errorf("tags type = %q, want array<string>", got)
	}
	amountTypes := strings.Join(byPath["amount"].Types, "|")
	if !strings.Contains(amountTypes, "int") || !strings.Contains(amountTypes, "long") {
		t.Errorf("amount types = %q, want int and long", amountTypes)
	}
	if got := byPath["address.geo.lat"].TypeLabel(); got != "double" {
		t.Errorf("address.geo.lat type = %q, want double", got)
	}
}

func TestMergeFieldInfos(t *testing.T) {
	base := []FieldInfo{{Path: "a", Types: []string{"string"}}, {Path: "b", Types: []string{"int"}}}
	extra := []FieldInfo{{Path: "a", Types: []string{"null"}}, {Path: "c", Types: []string{"date"}}}
	merged := MergeFieldInfos(base, extra)
	if len(merged) != 3 {
		t.Fatalf("merged len = %d, want 3: %v", len(merged), FieldPaths(merged))
	}
	byPath := map[string]FieldInfo{}
	for _, f := range merged {
		byPath[f.Path] = f
	}
	if strings.Join(byPath["a"].Types, "|") != "string|null" {
		t.Errorf("a types = %v, want [string null]", byPath["a"].Types)
	}
	if _, ok := byPath["c"]; !ok {
		t.Errorf("missing c")
	}
}

func completionFields() []FieldInfo {
	docs := []primitive.M{
		{
			"_id":       primitive.NewObjectID(),
			"orderNo":   "A1",
			"status":    "paid",
			"amount":    int32(10),
			"createdAt": primitive.NewDateTimeFromTime(primitive.NewObjectID().Timestamp()),
			"items": primitive.A{
				primitive.M{"sku": "S1", "qty": int32(2)},
			},
			"address": primitive.M{"city": "SH"},
		},
		{
			"orderNo": "A2",
			"status":  "new",
			"amount":  int64(20),
		},
	}
	return FieldsFromDocuments(docs)
}

func testRequest(mode CompletionMode, textBefore string) CompletionRequest {
	idx := len(textBefore)
	delim := func(c byte) bool {
		switch c {
		case ' ', '\t', '\n', '\r', '{', '}', '[', ']', ',', ':', '(', ')', '"', '\'':
			return true
		}
		return false
	}
	for idx > 0 && !delim(textBefore[idx-1]) {
		idx--
	}
	var quote byte
	if idx > 0 {
		c := textBefore[idx-1]
		if c == '"' || c == '\'' {
			quote = c
		}
	}
	return CompletionRequest{
		Mode:       mode,
		TextBefore: textBefore,
		Prefix:     textBefore[idx:],
		Quote:      quote,
	}
}

func suggestMap(t *testing.T, mode CompletionMode, textBefore string) map[string]Suggestion {
	t.Helper()
	c := NewCompleter(completionFields())
	suggestions := c.Complete(testRequest(mode, textBefore))
	byMain := make(map[string]Suggestion, len(suggestions))
	for _, s := range suggestions {
		byMain[s.Main] = s
	}
	return byMain
}

func assertHas(t *testing.T, got map[string]Suggestion, name string) Suggestion {
	t.Helper()
	s, ok := got[name]
	if !ok {
		t.Errorf("expected suggestion %q, got keys %v", name, mapKeys(got))
	}
	return s
}

func assertNotHas(t *testing.T, got map[string]Suggestion, name string) {
	t.Helper()
	if _, ok := got[name]; ok {
		t.Errorf("did not expect suggestion %q", name)
	}
}

func mapKeys(m map[string]Suggestion) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestCompleteQueryFilter(t *testing.T) {
	t.Run("root fields and top-level operators", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ ")
		s := assertHas(t, got, "orderNo")
		if s.Secondary != "string" {
			t.Errorf("orderNo secondary = %q, want string", s.Secondary)
		}
		assertHas(t, got, "items.sku")
		assertHas(t, got, "$and")
		assertHas(t, got, "$expr")
		assertNotHas(t, got, "$eq")
	})

	t.Run("root field prefix", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ sta")
		assertHas(t, got, "status")
		assertNotHas(t, got, "amount")
		assertNotHas(t, got, "$and")
	})

	t.Run("dotted field prefix", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ items.")
		assertHas(t, got, "items.sku")
		assertHas(t, got, "items.qty")
	})

	t.Run("field condition operators", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ status: { $")
		assertHas(t, got, "$eq")
		assertHas(t, got, "$in")
		assertHas(t, got, "$exists")
		assertHas(t, got, "$not")
		assertHas(t, got, "$elemMatch")
		assertNotHas(t, got, "$and")
		assertNotHas(t, got, "status")
	})

	t.Run("nested embedded field", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ address: { ci")
		assertHas(t, got, "city")
		assertNotHas(t, got, "orderNo")
	})

	t.Run("elemMatch subfields", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ items: { $elemMatch: { ")
		assertHas(t, got, "sku")
		assertHas(t, got, "qty")
	})

	t.Run("logical array root fields", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ $and: [ { sta")
		assertHas(t, got, "status")
	})

	t.Run("$expr object operators", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ $expr: { $g")
		assertHas(t, got, "$gt")
		assertHas(t, got, "$gte")
		assertNotHas(t, got, "status")
	})

	t.Run("$expr array field refs", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, `{ $expr: { $gt: [ "$amo`)
		s := assertHas(t, got, "$amount")
		if s.InsertText != `$amount"` {
			t.Errorf("insert = %q, want $amount\"", s.InsertText)
		}
		assertNotHas(t, got, "$status")
	})

	t.Run("value bson helpers", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ createdAt: ISO")
		assertHas(t, got, `ISODate("")`)
	})

	t.Run("string literal suppresses suggestions", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, `{ status: "pa`)
		if len(got) != 0 {
			t.Errorf("expected no suggestions inside string value, got %v", mapKeys(got))
		}
	})

	t.Run("$type aliases", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ status: { $type: str")
		assertHas(t, got, "string")
	})

	t.Run("$in expects array no suggestions", func(t *testing.T) {
		got := suggestMap(t, CompletionQuery, "{ status: { $in: ")
		if len(got) != 0 {
			t.Errorf("expected no suggestions after $in:, got %v", mapKeys(got))
		}
	})

	t.Run("quoted key", func(t *testing.T) {
		req := testRequest(CompletionQuery, `{ "sta`)
		c := NewCompleter(completionFields())
		suggestions := c.Complete(req)
		found := false
		for _, s := range suggestions {
			if s.Main == "status" {
				found = true
				if s.InsertText != `status"` {
					t.Errorf("insert = %q, want status\"", s.InsertText)
				}
			}
		}
		if !found {
			t.Errorf("expected quoted key suggestion status, got %v", suggestions)
		}
	})
}

func TestCompleteSort(t *testing.T) {
	got := suggestMap(t, CompletionSort, "{ cre")
	s := assertHas(t, got, "createdAt")
	if s.InsertText != "createdAt: <$0>" {
		t.Errorf("sort insert = %q", s.InsertText)
	}
	assertNotHas(t, got, "$gt")

	got = suggestMap(t, CompletionSort, "{ createdAt: ")
	assertHas(t, got, "1")
	assertHas(t, got, "-1")
}

func TestCompleteAggregationStages(t *testing.T) {
	t.Run("stage operators", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $ma")
		assertHas(t, got, "$match")
		assertNotHas(t, got, "$map")
		assertNotHas(t, got, "$group")
		assertNotHas(t, got, "$and")
		assertNotHas(t, got, "$lookupPipeline")
	})

	t.Run("$match root fields", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $match: { sta")
		assertHas(t, got, "status")
		assertNotHas(t, got, "$and")
	})

	t.Run("$match field operators", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $match: { status: { $")
		assertHas(t, got, "$in")
		assertNotHas(t, got, "$and")
	})

	t.Run("$match $expr field refs", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, `{ $match: { $expr: { $gt: [ "$amo`)
		s := assertHas(t, got, "$amount")
		if s.InsertText != `$amount"` {
			t.Errorf("insert = %q", s.InsertText)
		}
	})

	t.Run("$project keys and operators", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $project: { sta")
		assertHas(t, got, "status")

		got = suggestMap(t, CompletionAggregation, "{ $project: { full: { $con")
		assertHas(t, got, "$concat")
		assertHas(t, got, "$cond")
		assertHas(t, got, "$convert")
		assertNotHas(t, got, "status")
	})

	t.Run("$project field refs and literals", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, `{ $project: { total: "$amo`)
		s := assertHas(t, got, "$amount")
		if s.InsertText != `$amount"` {
			t.Errorf("insert = %q", s.InsertText)
		}
		got = suggestMap(t, CompletionAggregation, "{ $project: { total: ")
		assertHas(t, got, "1")
		assertHas(t, got, "0")
	})

	t.Run("$addFields expression keys", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $addFields: { full: { $mergeO")
		assertHas(t, got, "$mergeObjects")
	})

	t.Run("$group keys, accumulators, refs", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $group: { _")
		assertHas(t, got, "_id")

		got = suggestMap(t, CompletionAggregation, `{ $group: { _id: "$sta`)
		s := assertHas(t, got, "$status")
		if s.InsertText != `$status"` {
			t.Errorf("insert = %q", s.InsertText)
		}

		got = suggestMap(t, CompletionAggregation, "{ $group: { total: { $su")
		assertHas(t, got, "$sum")
		assertNotHas(t, got, "$gt")

		got = suggestMap(t, CompletionAggregation, `{ $group: { total: { $sum: "$amo`)
		assertHas(t, got, "$amount")

		got = suggestMap(t, CompletionAggregation, "{ $group: { _id: null, total: ")
		s = assertHas(t, got, "$sum")
		if s.InsertText != "{ $sum: <$0> }" {
			t.Errorf("accumulator template = %q", s.InsertText)
		}
	})

	t.Run("$sort fields", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $sort: { cre")
		s := assertHas(t, got, "createdAt")
		if s.InsertText != "createdAt: <$0>" {
			t.Errorf("insert = %q", s.InsertText)
		}
	})

	t.Run("$lookup keys and fields", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $lookup: { loc")
		assertHas(t, got, "localField")

		got = suggestMap(t, CompletionAggregation, `{ $lookup: { localField: "ord`)
		s := assertHas(t, got, "orderNo")
		if s.InsertText != `orderNo"` {
			t.Errorf("insert = %q", s.InsertText)
		}

		got = suggestMap(t, CompletionAggregation, `{ $lookup: { let: { oid: "$ord`)
		assertHas(t, got, "$orderNo")
	})

	t.Run("$unwind", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $unwind: { path: ")
		s := assertHas(t, got, "$items")
		if s.InsertText != `"$items"` {
			t.Errorf("insert = %q", s.InsertText)
		}
		got = suggestMap(t, CompletionAggregation, "{ $unwind: { preser")
		assertHas(t, got, "preserveNullAndEmptyArrays")

		got = suggestMap(t, CompletionAggregation, `{ $unwind: "$it`)
		s = assertHas(t, got, "$items")
		if s.InsertText != `$items"` {
			t.Errorf("insert = %q, want $items\"", s.InsertText)
		}
	})

	t.Run("$facet nested pipeline stage", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $facet: { recent: [ { $ma")
		assertHas(t, got, "$match")

		got = suggestMap(t, CompletionAggregation, "{ $facet: { recent: [ { $match: { sta")
		assertHas(t, got, "status")
	})

	t.Run("$unset field names", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, `{ $unset: [ "sta`)
		s := assertHas(t, got, "status")
		if s.InsertText != `status"` {
			t.Errorf("insert = %q", s.InsertText)
		}
	})

	t.Run("$replaceRoot newRoot", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $replaceRoot: { new")
		assertHas(t, got, "newRoot")
		got = suggestMap(t, CompletionAggregation, `{ $replaceRoot: { newRoot: "$add`)
		assertHas(t, got, "$address")
	})

	t.Run("$cond argument keys", func(t *testing.T) {
		got := suggestMap(t, CompletionAggregation, "{ $project: { v: { $cond: { th")
		assertHas(t, got, "then")
	})
}
