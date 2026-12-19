package component

import (
	"regexp"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/kopecmaciej/tview"
	"github.com/kopecmaciej/vi-mongo/internal/config"
	"github.com/kopecmaciej/vi-mongo/internal/manager"
	"github.com/kopecmaciej/vi-mongo/internal/mongo"
	"github.com/kopecmaciej/vi-mongo/internal/tui/core"
	"github.com/kopecmaciej/vi-mongo/internal/tui/modal"
	"github.com/kopecmaciej/vi-mongo/internal/util"
	"github.com/rs/zerolog/log"
)

type InputBar struct {
	*core.BaseElement
	*core.InputField

	historyModal    *modal.History
	style           *config.InputBarStyle
	enabled         bool
	autocompleteOn  bool
	fields          []mongo.FieldInfo
	completer       *mongo.Completer
	completionMode  mongo.CompletionMode
	lastPrefixStart int
	lastInserts     map[string]string
	defaultText     string
	pasteFunc       func() string
}

func NewInputBar(barId tview.Identifier, label string) *InputBar {
	i := &InputBar{
		BaseElement:    core.NewBaseElement(),
		InputField:     core.NewInputField(),
		enabled:        false,
		autocompleteOn: false,
	}

	i.InputField.SetLabel(" " + label + ": ")

	i.SetIdentifier(barId)
	i.SetAfterInitFunc(i.init)

	return i
}

func (i *InputBar) init() error {
	i.setStyle()
	i.setKeybindings()
	i.setLayout()

	cpFunc, pasteFunc := util.GetClipboard()
	i.pasteFunc = pasteFunc
	i.SetClipboard(cpFunc, pasteFunc)

	i.handleEvents()

	return nil
}

func (i *InputBar) setLayout() {
	i.SetBorder(true)
	i.SetAutocompleteMaxHeight(12)
}

func (i *InputBar) setStyle() {
	i.SetStyle(i.App.GetStyles())
	i.style = &i.App.GetStyles().InputBar
	i.SetLabelColor(i.style.LabelColor.Color())
	i.SetFieldTextColor(i.style.InputColor.Color())

	// Autocomplete styles
	a := i.style.Autocomplete
	background := a.BackgroundColor.Color()
	main := tcell.StyleDefault.
		Background(a.BackgroundColor.Color()).
		Foreground(a.TextColor.Color())
	selected := tcell.StyleDefault.
		Background(a.ActiveBackgroundColor.Color()).
		Foreground(a.ActiveTextColor.Color())
	second := tcell.StyleDefault.
		Background(a.BackgroundColor.Color()).
		Foreground(a.SecondaryTextColor.Color()).
		Italic(true)

	i.SetAutocompleteStyles(background, main, selected, second, true)
}

func (i *InputBar) isInitialState() bool {
	trimmed := strings.TrimSpace(i.GetText())
	if trimmed == "" {
		return true
	}
	noSpaces := strings.ReplaceAll(trimmed, " ", "")
	return noSpaces == "{}" || noSpaces == "[]"
}

func (i *InputBar) setKeybindings() {

	k := i.App.GetKeys()
	i.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlV && i.pasteFunc != nil && i.isInitialState() {
			clipText := strings.TrimSpace(i.pasteFunc())
			if clipText != "" && strings.HasPrefix(clipText, "{") && strings.HasSuffix(clipText, "}") {
				i.SetText(clipText)
				return nil
			}
		}

		switch event.Rune() {
		case '{':
			if i.GetWordAtCursor() == "" {
				i.SetWordAtCursor("{ <$0> }")
				return nil
			}
		case '[':
			if i.GetWordAtCursor() == "" {
				i.SetWordAtCursor("[ <$0> ]")
				return nil
			}
		}

		switch {
		case k.Contains(k.QueryBar.NextMarker, event.Name()):
			i.InputField.MoveToNextMarker()
			return nil
		case k.Contains(k.QueryBar.ShowHistory, event.Name()):
			if i.historyModal != nil {
				i.historyModal.Render()
			}
		case k.Contains(k.QueryBar.ClearInput, event.Name()):
			i.SetText("")
			go i.SetWordAtCursor(i.defaultText)
		}

		return event
	})
}

func (i *InputBar) handleEvents() {
	go i.HandleEvents(i.GetIdentifier(), func(event manager.EventMsg) {
		switch event.Message.Type {
		case manager.StyleChanged:
			i.setStyle()
		}

		switch sender := event.Sender; {
		case i.historyModal != nil && sender == i.historyModal.GetIdentifier():
			i.handleHistoryModalEvent(event.EventKey)
		}
	})
}

// SetDefaultText sets default text for the input bar
func (i *InputBar) SetDefaultText(text string) {
	i.defaultText = text
}

// DoneFuncHandler sets DoneFunc for the input bar
// It accepts two functions: accept and reject which are called
// when user accepts or rejects the input
func (i *InputBar) DoneFuncHandler(accept func(string), reject func()) {
	i.SetDoneFunc(func(key tcell.Key) {
		switch key {
		case tcell.KeyEsc:
			i.Close()
			reject()
		case tcell.KeyEnter:
			i.Close()
			text := i.GetText()
			accept(text)
		}
	})
}

// EnableHistory enables history modal
func (i *InputBar) EnableHistory() {
	i.historyModal = modal.NewHistoryModal()

	if err := i.historyModal.Init(i.App); err != nil {
		log.Error().Err(err).Msg("Error initializing history modal")
	}
}

// EnableQueryAutocomplete enables context-aware completion for the filter bar.
func (i *InputBar) EnableQueryAutocomplete() {
	i.enableCompletion(mongo.CompletionQuery)
}

// EnableSortAutocomplete enables field-only completion for the sort bar.
func (i *InputBar) EnableSortAutocomplete() {
	i.enableCompletion(mongo.CompletionSort)
}

// EnableAggregationAutocomplete enables context-aware completion for
// aggregation stages (stage operators, fields, query/expression operators).
func (i *InputBar) EnableAggregationAutocomplete() {
	i.enableCompletion(mongo.CompletionAggregation)
}

func (i *InputBar) enableCompletion(mode mongo.CompletionMode) {
	i.completionMode = mode

	i.SetAutocompleteFunc(func(string) (entries []tview.AutocompleteItem) {
		before := i.GetTextBeforeCursor()
		full := i.GetText()
		after := ""
		if strings.HasPrefix(full, before) {
			after = full[len(before):]
		}
		prefixStart, prefix, quote := scanTypedPrefix(before)
		hasClosing := quote != 0 && len(after) > 0 && after[0] == quote

		if i.completer == nil {
			i.completer = mongo.NewCompleter(i.fields)
		}
		suggestions := i.completer.Complete(mongo.CompletionRequest{
			Mode:            i.completionMode,
			TextBefore:      before,
			Prefix:          prefix,
			Quote:           quote,
			HasClosingQuote: hasClosing,
		})

		i.lastPrefixStart = prefixStart
		i.lastInserts = make(map[string]string, len(suggestions))
		entries = make([]tview.AutocompleteItem, 0, len(suggestions))
		for _, s := range suggestions {
			entries = append(entries, tview.AutocompleteItem{Main: s.Main, Secondary: s.Secondary})
			i.lastInserts[s.Main] = s.InsertText
		}
		return entries
	})

	i.SetAutocompletedFunc(func(text string, index, source int) bool {
		if source == 0 {
			return false
		}
		insert, ok := i.lastInserts[text]
		if !ok {
			insert = text
		}
		i.applyCompletionInsert(insert)
		return true
	})
}

func isTypedPrefixDelimiter(c byte) bool {
	switch c {
	case ' ', '\t', '\n', '\r', '{', '}', '[', ']', ',', ':', '(', ')', '"', '\'':
		return true
	}
	return false
}

// scanTypedPrefix walks back from the cursor to the start of the token being
// typed, allowing the completion engine to replace only that token while
// preserving punctuation such as quotes, braces and colons.
func scanTypedPrefix(before string) (prefixStart int, prefix string, quote byte) {
	idx := len(before)
	for idx > 0 && !isTypedPrefixDelimiter(before[idx-1]) {
		idx--
	}
	prefixStart = idx
	prefix = before[idx:]
	if prefixStart > 0 {
		c := before[prefixStart-1]
		if c == '"' || c == '\'' {
			quote = c
		}
	}
	return prefixStart, prefix, quote
}

var completionMarkerRegex = regexp.MustCompile(`<\$[0-9]+>`)

func (i *InputBar) applyCompletionInsert(insert string) {
	before := i.GetTextBeforeCursor()
	full := i.GetText()
	after := ""
	if strings.HasPrefix(full, before) {
		after = full[len(before):]
	}
	start := i.lastPrefixStart
	if start < 0 || start > len(before) {
		start = len(before)
	}
	cursor := len(insert)
	if loc := completionMarkerRegex.FindStringIndex(insert); loc != nil {
		cursor = loc[0]
		insert = insert[:loc[0]] + insert[loc[1]:]
	}
	newText := before[:start] + insert + after
	i.SetText(newText)
	i.SetCursorPosition(start + cursor)
}

// LoadSchemaFields sets the field metadata used for completion.
func (i *InputBar) LoadSchemaFields(fields []mongo.FieldInfo) {
	i.fields = fields
	i.completer = mongo.NewCompleter(fields)
}

// SetTextPreserveCursor sets the text of the bar while keeping the cursor
// at its current position. If the cursor is beyond the new text length,
// it ends up at the end naturally via moveCursor clamping.
func (i *InputBar) SetTextPreserveCursor(text string) {
	col := i.GetCursorPosition()
	i.SetText(text)
	i.SetCursorPosition(col)
}

// Open enables the bar and populates it with text.
// If text is empty, it shows the default placeholder instead.
func (i *InputBar) Open(text string) {
	i.Enable()
	if text != "" {
		i.SetTextPreserveCursor(text)
	} else if i.GetText() == "" {
		go i.App.QueueUpdateDraw(func() {
			i.SetWordAtCursor(i.defaultText)
		})
	}
}

// Close disables the bar. Safe to call when already closed.
func (i *InputBar) Close() {
	i.Disable()
}

// Toggle opens the bar with text if closed, or closes it if open.
func (i *InputBar) Toggle(text string) {
	if i.IsEnabled() {
		i.Close()
	} else {
		i.Open(text)
	}
}

func (i *InputBar) handleHistoryModalEvent(eventKey *tcell.EventKey) {
	switch {
	case i.App.GetKeys().Contains(i.App.GetKeys().History.AcceptEntry, eventKey.Name()):
		go i.App.QueueUpdateDraw(func() {
			i.SetText(i.historyModal.GetText())
			i.App.SetFocus(i)
		})
	case i.App.GetKeys().Contains(i.App.GetKeys().History.CloseHistory, eventKey.Name()):
		go i.App.QueueUpdateDraw(func() {
			i.App.SetFocus(i)
		})
	default:
		return
	}
}
