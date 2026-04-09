package ingest

import "fmt"

// Processor is the interface that all ingest processors must implement.
type Processor interface {
	// Execute applies this processor to the given document.
	Execute(doc map[string]interface{}) error
	// Type returns the processor type name (e.g. "set", "remove").
	Type() string
}

// Pipeline is a named sequence of processors applied to a document at index time.
type Pipeline struct {
	ID          string
	Description string
	Processors  []Processor
}

// Execute runs all processors in order. If any processor returns an error,
// execution stops and the error is returned.
func (p *Pipeline) Execute(doc map[string]interface{}) error {
	for _, proc := range p.Processors {
		if err := proc.Execute(doc); err != nil {
			return fmt.Errorf("processor %q failed: %w", proc.Type(), err)
		}
	}
	return nil
}

// ParsePipeline builds a Pipeline from a raw map (JSON-decoded request body).
// The raw map is expected to have an optional "description" key and a
// "processors" key whose value is a []interface{} of processor definitions.
func ParsePipeline(id string, raw map[string]interface{}) (*Pipeline, error) {
	p := &Pipeline{ID: id}

	if desc, ok := raw["description"].(string); ok {
		p.Description = desc
	}

	procList, _ := raw["processors"].([]interface{})
	for i, item := range procList {
		procMap, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("processor[%d] is not an object", i)
		}
		proc, err := parseProcessor(procMap)
		if err != nil {
			return nil, fmt.Errorf("processor[%d]: %w", i, err)
		}
		p.Processors = append(p.Processors, proc)
	}

	return p, nil
}

// parseProcessor dispatches to the per-type parser based on the single key
// present in the processor object (e.g. {"set": {"field": "x", "value": 1}}).
func parseProcessor(raw map[string]interface{}) (Processor, error) {
	for typeName, params := range raw {
		paramsMap, ok := params.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("params for %q must be an object", typeName)
		}
		switch typeName {
		case "set":
			return parseSetProcessor(paramsMap)
		case "remove":
			return parseRemoveProcessor(paramsMap)
		case "rename":
			return parseRenameProcessor(paramsMap)
		case "lowercase":
			return parseLowercaseProcessor(paramsMap)
		case "uppercase":
			return parseUppercaseProcessor(paramsMap)
		case "trim":
			return parseTrimProcessor(paramsMap)
		case "convert":
			return parseConvertProcessor(paramsMap)
		case "script":
			return parseScriptProcessor(paramsMap)
		default:
			return nil, fmt.Errorf("unknown processor type %q", typeName)
		}
	}
	return nil, fmt.Errorf("processor object is empty")
}
