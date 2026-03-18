package encoding

import (
	"errors"
	"math/big"
	"strings"
)

const (
	base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	base           = 62
)

func EncodeUint64(n uint64) string {
	if n == 0 {
		return "0"
	}

	var sb strings.Builder
	for n > 0 {
		rem := n % base
		sb.WriteByte(base62Alphabet[rem])
		n /= base
	}

	return reverse(sb.String())
}

func DecodeUint64(s string) (uint64, error) {
	var n big.Int
	for _, c := range s {
		i := strings.IndexByte(base62Alphabet, byte(c))
		if i == -1 {
			return 0, errors.New("invalid base62 character")
		}

		n.Mul(&n, big.NewInt(base))
		n.Add(&n, big.NewInt(int64(i)))
	}

	if !n.IsUint64() {
		return 0, errors.New("value too large for uint64")
	}

	return n.Uint64(), nil
}

func reverse(s string) string {
	r := []rune(s)

	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}

	return string(r)
}
