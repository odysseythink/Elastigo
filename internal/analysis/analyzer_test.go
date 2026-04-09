package analysis

import "testing"

func TestStandardAnalyzer(t *testing.T) {
	tokens := Analyze("Hello, World! 123", "standard")
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d: %v", len(tokens), tokens)
	}
	if tokens[0].Token != "hello" {
		t.Errorf("expected 'hello', got '%s'", tokens[0].Token)
	}
	if tokens[1].Token != "world" {
		t.Errorf("expected 'world', got '%s'", tokens[1].Token)
	}
	if tokens[2].Token != "123" {
		t.Errorf("expected '123', got '%s'", tokens[2].Token)
	}
	// Check positions are sequential
	for i, tok := range tokens {
		if tok.Position != i {
			t.Errorf("token %d position: expected %d, got %d", i, i, tok.Position)
		}
	}
}

func TestKeywordAnalyzer(t *testing.T) {
	tokens := Analyze("Hello World", "keyword")
	if len(tokens) != 1 {
		t.Fatalf("expected 1 token, got %d", len(tokens))
	}
	if tokens[0].Token != "Hello World" {
		t.Errorf("expected 'Hello World', got '%s'", tokens[0].Token)
	}
	if tokens[0].StartOffset != 0 {
		t.Errorf("expected start offset 0, got %d", tokens[0].StartOffset)
	}
	if tokens[0].EndOffset != 11 {
		t.Errorf("expected end offset 11, got %d", tokens[0].EndOffset)
	}
}

func TestWhitespaceAnalyzer(t *testing.T) {
	tokens := Analyze("Hello World FOO", "whitespace")
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d", len(tokens))
	}
	// Whitespace preserves case
	if tokens[0].Token != "Hello" {
		t.Errorf("expected 'Hello', got '%s'", tokens[0].Token)
	}
	if tokens[1].Token != "World" {
		t.Errorf("expected 'World', got '%s'", tokens[1].Token)
	}
	if tokens[2].Token != "FOO" {
		t.Errorf("expected 'FOO', got '%s'", tokens[2].Token)
	}
}

func TestSimpleAnalyzer(t *testing.T) {
	tokens := Analyze("Hello123 World", "simple")
	// simple splits on non-letter, so "Hello" (123 is non-letter, skipped) and "World" = 2 tokens
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d: %v", len(tokens), tokens)
	}
	if tokens[0].Token != "hello" {
		t.Errorf("expected 'hello', got '%s'", tokens[0].Token)
	}
	if tokens[1].Token != "world" {
		t.Errorf("expected 'world', got '%s'", tokens[1].Token)
	}
}

func TestKeywordEmptyText(t *testing.T) {
	tokens := Analyze("", "keyword")
	if len(tokens) != 0 {
		t.Errorf("expected 0 tokens for empty text, got %d", len(tokens))
	}
}
