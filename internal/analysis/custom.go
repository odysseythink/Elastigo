package analysis

// CustomAnalyzerConfig holds the configuration for building a custom analyzer pipeline.
type CustomAnalyzerConfig struct {
	// CharFilters is an ordered list of char filter names to apply before tokenization.
	CharFilters []string
	// Tokenizer is the name of the tokenizer to use.
	Tokenizer string
	// TokenFilters is an ordered list of token filter names to apply after tokenization.
	TokenFilters []string
}

// CustomAnalyzer executes a configurable char_filter → tokenizer → token_filter pipeline.
type CustomAnalyzer struct {
	charFilters  []CharFilter
	tokenizer    Tokenizer
	tokenFilters []TokenFilter
}

// NewCustomAnalyzer builds a CustomAnalyzer from a CustomAnalyzerConfig.
// Unknown tokenizer names fall back to the standard tokenizer.
// Unknown char/token filter names are silently skipped.
func NewCustomAnalyzer(cfg CustomAnalyzerConfig) *CustomAnalyzer {
	ca := &CustomAnalyzer{
		tokenizer: GetTokenizer(cfg.Tokenizer),
	}

	for _, name := range cfg.CharFilters {
		switch name {
		case "html_strip":
			ca.charFilters = append(ca.charFilters, HTMLStripCharFilter{})
		// Additional named char filters can be added here.
		}
	}

	for _, name := range cfg.TokenFilters {
		if f := GetTokenFilter(name); f != nil {
			ca.tokenFilters = append(ca.tokenFilters, f)
		}
	}

	return ca
}

// Analyze runs the full pipeline: char filters → tokenizer → token filters.
func (ca *CustomAnalyzer) Analyze(text string) []Token {
	// 1. Apply char filters.
	for _, cf := range ca.charFilters {
		text = cf.Filter(text)
	}

	// 2. Tokenize.
	tokens := ca.tokenizer.Tokenize(text)

	// 3. Apply token filters.
	for _, tf := range ca.tokenFilters {
		tokens = tf.Filter(tokens)
	}

	return tokens
}
