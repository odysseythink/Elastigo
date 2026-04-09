package script

import (
	"fmt"
	"math"
)

// Eval evaluates a Painless-subset expression against a document and params map.
// Returns the result as interface{} which will be one of: float64, bool, string, nil.
func Eval(expr string, doc map[string]interface{}, params map[string]interface{}) (interface{}, error) {
	node, err := Parse(expr)
	if err != nil {
		return nil, fmt.Errorf("script parse error: %w", err)
	}
	return evalNode(node, doc, params)
}

// EvalBool evaluates an expression and coerces the result to bool.
func EvalBool(expr string, doc map[string]interface{}, params map[string]interface{}) (bool, error) {
	result, err := Eval(expr, doc, params)
	if err != nil {
		return false, err
	}
	return toBool(result)
}

// EvalFloat64 evaluates an expression and coerces the result to float64.
func EvalFloat64(expr string, doc map[string]interface{}, params map[string]interface{}) (float64, error) {
	result, err := Eval(expr, doc, params)
	if err != nil {
		return 0, err
	}
	return toFloat64(result)
}

// ---------------------------------------------------------------------------
// Evaluator
// ---------------------------------------------------------------------------

func evalNode(node Node, doc map[string]interface{}, params map[string]interface{}) (interface{}, error) {
	switch n := node.(type) {
	case LiteralNode:
		return n.Value, nil

	case DocAccessNode:
		if doc == nil {
			return nil, nil
		}
		return doc[n.FieldName], nil

	case ParamAccessNode:
		if params == nil {
			return nil, nil
		}
		return params[n.ParamName], nil

	case UnaryNode:
		return evalUnary(n, doc, params)

	case BinaryNode:
		return evalBinary(n, doc, params)

	default:
		return nil, fmt.Errorf("unknown node type %T", node)
	}
}

func evalUnary(n UnaryNode, doc, params map[string]interface{}) (interface{}, error) {
	val, err := evalNode(n.Operand, doc, params)
	if err != nil {
		return nil, err
	}
	switch n.Op {
	case "!":
		b, err := toBool(val)
		if err != nil {
			return nil, fmt.Errorf("! operator requires bool operand: %w", err)
		}
		return !b, nil
	default:
		return nil, fmt.Errorf("unknown unary operator %q", n.Op)
	}
}

func evalBinary(n BinaryNode, doc, params map[string]interface{}) (interface{}, error) {
	// Short-circuit for boolean operators
	if n.Op == "&&" {
		left, err := evalNode(n.Left, doc, params)
		if err != nil {
			return nil, err
		}
		lb, err := toBool(left)
		if err != nil {
			return nil, fmt.Errorf("&& left operand: %w", err)
		}
		if !lb {
			return false, nil
		}
		right, err := evalNode(n.Right, doc, params)
		if err != nil {
			return nil, err
		}
		rb, err := toBool(right)
		if err != nil {
			return nil, fmt.Errorf("&& right operand: %w", err)
		}
		return rb, nil
	}

	if n.Op == "||" {
		left, err := evalNode(n.Left, doc, params)
		if err != nil {
			return nil, err
		}
		lb, err := toBool(left)
		if err != nil {
			return nil, fmt.Errorf("|| left operand: %w", err)
		}
		if lb {
			return true, nil
		}
		right, err := evalNode(n.Right, doc, params)
		if err != nil {
			return nil, err
		}
		rb, err := toBool(right)
		if err != nil {
			return nil, fmt.Errorf("|| right operand: %w", err)
		}
		return rb, nil
	}

	// Evaluate both sides
	left, err := evalNode(n.Left, doc, params)
	if err != nil {
		return nil, err
	}
	right, err := evalNode(n.Right, doc, params)
	if err != nil {
		return nil, err
	}

	switch n.Op {
	case "+", "-", "*", "/":
		return evalArithmetic(left, right, n.Op)
	case ">", "<", ">=", "<=", "==", "!=":
		return evalComparison(left, right, n.Op)
	default:
		return nil, fmt.Errorf("unknown operator %q", n.Op)
	}
}

func evalArithmetic(left, right interface{}, op string) (interface{}, error) {
	lf, err := toFloat64(left)
	if err != nil {
		return nil, fmt.Errorf("arithmetic %s left operand: %w", op, err)
	}
	rf, err := toFloat64(right)
	if err != nil {
		return nil, fmt.Errorf("arithmetic %s right operand: %w", op, err)
	}
	switch op {
	case "+":
		return lf + rf, nil
	case "-":
		return lf - rf, nil
	case "*":
		return lf * rf, nil
	case "/":
		if rf == 0 {
			return math.NaN(), nil
		}
		return lf / rf, nil
	}
	return nil, fmt.Errorf("unknown arithmetic operator %q", op)
}

func evalComparison(left, right interface{}, op string) (interface{}, error) {
	// Equality can compare any type
	if op == "==" {
		return left == right, nil
	}
	if op == "!=" {
		return left != right, nil
	}

	// Numeric comparisons
	lf, errL := toFloat64(left)
	rf, errR := toFloat64(right)
	if errL == nil && errR == nil {
		switch op {
		case ">":
			return lf > rf, nil
		case "<":
			return lf < rf, nil
		case ">=":
			return lf >= rf, nil
		case "<=":
			return lf <= rf, nil
		}
	}

	// String comparisons
	ls, lok := left.(string)
	rs, rok := right.(string)
	if lok && rok {
		switch op {
		case ">":
			return ls > rs, nil
		case "<":
			return ls < rs, nil
		case ">=":
			return ls >= rs, nil
		case "<=":
			return ls <= rs, nil
		}
	}

	return nil, fmt.Errorf("cannot compare %T and %T with %s", left, right, op)
}

// ---------------------------------------------------------------------------
// Type coercions
// ---------------------------------------------------------------------------

func toFloat64(v interface{}) (float64, error) {
	switch val := v.(type) {
	case float64:
		return val, nil
	case float32:
		return float64(val), nil
	case int:
		return float64(val), nil
	case int32:
		return float64(val), nil
	case int64:
		return float64(val), nil
	case bool:
		if val {
			return 1, nil
		}
		return 0, nil
	case nil:
		return 0, nil
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", v)
	}
}

func toBool(v interface{}) (bool, error) {
	switch val := v.(type) {
	case bool:
		return val, nil
	case float64:
		return val != 0, nil
	case nil:
		return false, nil
	default:
		return false, fmt.Errorf("cannot convert %T to bool", v)
	}
}
