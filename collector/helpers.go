package collector

import (
	"fmt"
	"strconv"
	"strings"
)

// toFloat64 converts an interface{} value to float64.
// Handles json.Number, float64, int, and similar numeric types.
func toFloat64(v interface{}) (float64, error) {
	switch val := v.(type) {
	case float64:
		return val, nil
	case float32:
		return float64(val), nil
	case int:
		return float64(val), nil
	case int64:
		return float64(val), nil
	case string:
		s := strings.TrimSpace(val)
		if s == "" {
			return 0, fmt.Errorf("cannot convert empty string to float64")
		}
		// Handle values with optional unit suffix, e.g. "3.10 V" or "-2.1dBm".
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return f, nil
		}
		for i := len(s); i > 0; i-- {
			if f, err := strconv.ParseFloat(strings.TrimSpace(s[:i]), 64); err == nil {
				return f, nil
			}
		}
		return 0, fmt.Errorf("cannot convert string %q to float64", val)
	case nil:
		return 0, nil
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", v)
	}
}

