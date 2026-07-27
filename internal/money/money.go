package money

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	ErrInvalidAmount = errors.New("invalid money amount")
	amountRegex      = regexp.MustCompile(`^\s*₱?\s*([0-9,]+)(?:\.([0-9]{1,2}))?\s*$`)
)

// CentavosToPesoString formats a centavos integer as a Philippine Peso currency string (e.g. ₱1,234.56).
func CentavosToPesoString(centavos int64) string {
	sign := ""
	if centavos < 0 {
		sign = "-"
		centavos = -centavos
	}

	pesos := centavos / 100
	cents := centavos % 100

	// Format pesos with thousands separators
	pesosStr := strconv.FormatInt(pesos, 10)
	var sb strings.Builder
	l := len(pesosStr)
	for i, c := range pesosStr {
		sb.WriteRune(c)
		if (l-i-1)%3 == 0 && i != l-1 {
			sb.WriteRune(',')
		}
	}

	return fmt.Sprintf("%s₱%s.%02d", sign, sb.String(), cents)
}

// ParsePesoStringToCentavos parses a decimal peso input (e.g. "1,234.56", "₱25", "100.5") into int64 centavos.
func ParsePesoStringToCentavos(pesoStr string) (int64, error) {
	matches := amountRegex.FindStringSubmatch(pesoStr)
	if len(matches) == 0 {
		return 0, ErrInvalidAmount
	}

	pesosPart := strings.ReplaceAll(matches[1], ",", "")
	centsPart := matches[2]

	pesos, err := strconv.ParseInt(pesosPart, 10, 64)
	if err != nil {
		return 0, ErrInvalidAmount
	}

	var cents int64
	if centsPart != "" {
		cents, err = strconv.ParseInt(centsPart, 10, 64)
		if err != nil {
			return 0, ErrInvalidAmount
		}
		if len(centsPart) == 1 {
			cents *= 10
		}
	}

	return pesos*100 + cents, nil
}
