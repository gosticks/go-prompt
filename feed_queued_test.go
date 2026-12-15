package prompt

import "testing"

// newFeedTestPrompt returns a Prompt with text in its buffer and a completer
// that suggests the text plus "t", counting the calls for a non-empty text.
func newFeedTestPrompt(text string, calls *int) *Prompt {
	completer := func(d Document) []Suggest {
		if d.Text == "" {
			return []Suggest{{Text: "help"}}
		}
		*calls++
		return []Suggest{{Text: d.Text + "t"}}
	}
	p := &Prompt{
		buf:         NewBuffer(),
		history:     NewHistory(),
		completion:  NewCompletionManager(completer, 6),
		keyBindMode: EmacsKeyBind,
	}
	p.buf.InsertText(text, false, true)
	return p
}

func queue(keys ...string) chan []byte {
	ch := make(chan []byte, len(keys))
	for _, k := range keys {
		ch <- []byte(k)
	}
	return ch
}

func TestFeedQueuedCompletesOncePerBatch(t *testing.T) {
	var calls int
	p := newFeedTestPrompt("abcdef", &calls)

	shouldExit, exec := p.feedQueued([]byte{0x7f}, queue("\x7f", "\x7f"))

	if shouldExit || exec != nil {
		t.Fatalf("feedQueued() = %v, %v, want false, nil", shouldExit, exec)
	}
	if got := p.buf.Text(); got != "abc" {
		t.Errorf("text = %q, want %q", got, "abc")
	}
	if calls != 0 {
		t.Errorf("completer ran %d times for the typed text, want 0: Run completes once after the batch", calls)
	}
}

func TestFeedQueuedCompletesBeforeTab(t *testing.T) {
	var calls int
	p := newFeedTestPrompt("", &calls)

	p.feedQueued([]byte("g"), queue("i", "\t"))

	s, ok := p.completion.GetSelectedSuggestion()
	if !ok || s.Text != "git" {
		t.Errorf("selected suggestion = %q, %v, want %q: Tab must see the suggestions for the text before it", s.Text, ok, "git")
	}
}

func TestFeedQueuedStopsAtEnter(t *testing.T) {
	var calls int
	p := newFeedTestPrompt("ls", &calls)
	p.renderer = &Render{
		out:                &recordingWriter{},
		col:                80,
		row:                24,
		livePrefixCallback: func() (string, bool) { return "", false },
	}
	bufCh := queue("\r", "x")

	_, exec := p.feedQueued([]byte("a"), bufCh)

	if exec == nil || exec.input != "lsa" {
		t.Fatalf("exec = %+v, want input %q", exec, "lsa")
	}
	if len(bufCh) != 1 {
		t.Errorf("%d keys left in the queue, want 1: the key after Enter belongs to the next line", len(bufCh))
	}
}
