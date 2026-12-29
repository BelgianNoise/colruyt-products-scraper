package numbers

import "strconv"

// Float32ToExactFloat64 keeps the decimals as written: float64(float32(1.88)) is 1.8799999952316284.
func Float32ToExactFloat64(f float32) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(float64(f), 'f', -1, 32), 64)
	return v
}

func Float32ToExactFloat64OrNilIfZero(f float32) *float64 {
	if f == 0 {
		return nil
	}
	v := Float32ToExactFloat64(f)
	return &v
}

func ParseFloat64OrNilIfEmpty(s string) (*float64, error) {
	if s == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func IntOrNilIfZero(i int) *int {
	if i == 0 {
		return nil
	}
	return &i
}
