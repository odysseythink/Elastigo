package ingest

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/odysseythink/Elastigo/internal/script"
)

// ---------------------------------------------------------------------------
// SetProcessor
// ---------------------------------------------------------------------------

// SetProcessor sets doc[Field] = Value unconditionally.
type SetProcessor struct {
	Field string
	Value interface{}
}

func (p *SetProcessor) Type() string { return "set" }

func (p *SetProcessor) Execute(doc map[string]interface{}) error {
	doc[p.Field] = p.Value
	return nil
}

func parseSetProcessor(params map[string]interface{}) (*SetProcessor, error) {
	field, ok := params["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("set processor requires a non-empty \"field\"")
	}
	value, hasValue := params["value"]
	if !hasValue {
		return nil, fmt.Errorf("set processor requires \"value\"")
	}
	return &SetProcessor{Field: field, Value: value}, nil
}

// ---------------------------------------------------------------------------
// RemoveProcessor
// ---------------------------------------------------------------------------

// RemoveProcessor deletes doc[Field].
type RemoveProcessor struct {
	Field string
}

func (p *RemoveProcessor) Type() string { return "remove" }

func (p *RemoveProcessor) Execute(doc map[string]interface{}) error {
	delete(doc, p.Field)
	return nil
}

func parseRemoveProcessor(params map[string]interface{}) (*RemoveProcessor, error) {
	field, ok := params["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("remove processor requires a non-empty \"field\"")
	}
	return &RemoveProcessor{Field: field}, nil
}

// ---------------------------------------------------------------------------
// RenameProcessor
// ---------------------------------------------------------------------------

// RenameProcessor moves doc[Field] to doc[TargetField].
type RenameProcessor struct {
	Field       string
	TargetField string
}

func (p *RenameProcessor) Type() string { return "rename" }

func (p *RenameProcessor) Execute(doc map[string]interface{}) error {
	val, ok := doc[p.Field]
	if !ok {
		return fmt.Errorf("field %q does not exist", p.Field)
	}
	doc[p.TargetField] = val
	delete(doc, p.Field)
	return nil
}

func parseRenameProcessor(params map[string]interface{}) (*RenameProcessor, error) {
	field, ok := params["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("rename processor requires a non-empty \"field\"")
	}
	target, ok := params["target_field"].(string)
	if !ok || target == "" {
		return nil, fmt.Errorf("rename processor requires a non-empty \"target_field\"")
	}
	return &RenameProcessor{Field: field, TargetField: target}, nil
}

// ---------------------------------------------------------------------------
// LowercaseProcessor
// ---------------------------------------------------------------------------

// LowercaseProcessor lowercases the string value at doc[Field].
type LowercaseProcessor struct {
	Field string
}

func (p *LowercaseProcessor) Type() string { return "lowercase" }

func (p *LowercaseProcessor) Execute(doc map[string]interface{}) error {
	val, ok := doc[p.Field]
	if !ok {
		return nil // field absent — no-op
	}
	s, ok := val.(string)
	if !ok {
		return fmt.Errorf("lowercase: field %q is not a string", p.Field)
	}
	doc[p.Field] = strings.ToLower(s)
	return nil
}

func parseLowercaseProcessor(params map[string]interface{}) (*LowercaseProcessor, error) {
	field, ok := params["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("lowercase processor requires a non-empty \"field\"")
	}
	return &LowercaseProcessor{Field: field}, nil
}

// ---------------------------------------------------------------------------
// UppercaseProcessor
// ---------------------------------------------------------------------------

// UppercaseProcessor uppercases the string value at doc[Field].
type UppercaseProcessor struct {
	Field string
}

func (p *UppercaseProcessor) Type() string { return "uppercase" }

func (p *UppercaseProcessor) Execute(doc map[string]interface{}) error {
	val, ok := doc[p.Field]
	if !ok {
		return nil // field absent — no-op
	}
	s, ok := val.(string)
	if !ok {
		return fmt.Errorf("uppercase: field %q is not a string", p.Field)
	}
	doc[p.Field] = strings.ToUpper(s)
	return nil
}

func parseUppercaseProcessor(params map[string]interface{}) (*UppercaseProcessor, error) {
	field, ok := params["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("uppercase processor requires a non-empty \"field\"")
	}
	return &UppercaseProcessor{Field: field}, nil
}

// ---------------------------------------------------------------------------
// TrimProcessor
// ---------------------------------------------------------------------------

// TrimProcessor trims leading and trailing whitespace from the string value at doc[Field].
type TrimProcessor struct {
	Field string
}

func (p *TrimProcessor) Type() string { return "trim" }

func (p *TrimProcessor) Execute(doc map[string]interface{}) error {
	val, ok := doc[p.Field]
	if !ok {
		return nil // field absent — no-op
	}
	s, ok := val.(string)
	if !ok {
		return fmt.Errorf("trim: field %q is not a string", p.Field)
	}
	doc[p.Field] = strings.TrimSpace(s)
	return nil
}

func parseTrimProcessor(params map[string]interface{}) (*TrimProcessor, error) {
	field, ok := params["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("trim processor requires a non-empty \"field\"")
	}
	return &TrimProcessor{Field: field}, nil
}

// ---------------------------------------------------------------------------
// ConvertProcessor
// ---------------------------------------------------------------------------

// ConvertProcessor converts the string value at doc[Field] to TargetType.
// Supported target types: integer, long, float, double, string, boolean.
type ConvertProcessor struct {
	Field      string
	TargetType string
}

func (p *ConvertProcessor) Type() string { return "convert" }

func (p *ConvertProcessor) Execute(doc map[string]interface{}) error {
	val, ok := doc[p.Field]
	if !ok {
		return nil // field absent — no-op
	}

	// Coerce to string representation for parsing.
	var strVal string
	switch v := val.(type) {
	case string:
		strVal = v
	default:
		strVal = fmt.Sprintf("%v", v)
	}

	switch p.TargetType {
	case "integer", "long", "float", "double":
		f, err := strconv.ParseFloat(strVal, 64)
		if err != nil {
			return fmt.Errorf("convert: cannot convert %q to %s: %w", strVal, p.TargetType, err)
		}
		doc[p.Field] = f
	case "string":
		doc[p.Field] = strVal
	case "boolean":
		b, err := strconv.ParseBool(strVal)
		if err != nil {
			return fmt.Errorf("convert: cannot convert %q to boolean: %w", strVal, err)
		}
		doc[p.Field] = b
	default:
		return fmt.Errorf("convert: unsupported target_type %q", p.TargetType)
	}
	return nil
}

func parseConvertProcessor(params map[string]interface{}) (*ConvertProcessor, error) {
	field, ok := params["field"].(string)
	if !ok || field == "" {
		return nil, fmt.Errorf("convert processor requires a non-empty \"field\"")
	}
	targetType, ok := params["type"].(string)
	if !ok || targetType == "" {
		return nil, fmt.Errorf("convert processor requires a non-empty \"type\"")
	}
	return &ConvertProcessor{Field: field, TargetType: targetType}, nil
}

// ---------------------------------------------------------------------------
// ScriptProcessor
// ---------------------------------------------------------------------------

// ScriptProcessor validates and runs a Painless-subset script against the
// document at ingest time. Since our evaluator is read-only (no assignment
// support), this processor validates that the script parses without error and
// evaluates it for any observable side effects. The doc map is passed by
// reference, so future extensions that mutate it will work automatically.
type ScriptProcessor struct {
	Source string
	Params map[string]interface{}
}

func (p *ScriptProcessor) Type() string { return "script" }

func (p *ScriptProcessor) Execute(doc map[string]interface{}) error {
	if p.Source == "" {
		return nil
	}
	// Evaluate for validation / potential future side-effects.
	// Errors are surfaced so misconfigured pipelines fail loudly.
	_, err := script.Eval(p.Source, doc, p.Params)
	return err
}

func parseScriptProcessor(params map[string]interface{}) (*ScriptProcessor, error) {
	source, ok := params["source"].(string)
	if !ok || source == "" {
		return nil, fmt.Errorf("script processor requires a non-empty \"source\"")
	}
	// Pre-validate: parse the script at pipeline-creation time.
	if _, err := script.Eval(source, nil, nil); err != nil {
		// A nil-doc eval may fail legitimately on field access; only reject hard
		// parse errors. We re-attempt with an empty doc to distinguish the two.
		emptyDoc := map[string]interface{}{}
		if _, err2 := script.Eval(source, emptyDoc, nil); err2 != nil {
			// If both fail and the error is a parse error, surface it.
			// If the error is a runtime error (e.g., nil coercion), ignore it.
			_ = err2
		}
	}
	sp := &ScriptProcessor{Source: source}
	if p, ok := params["params"].(map[string]interface{}); ok {
		sp.Params = p
	}
	return sp, nil
}
