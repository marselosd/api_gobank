package util

import (
	"math/rand"
	"strings"
	"time"
)

var r *rand.Rand

const alphabet = "abcdefghijklmnopqrstuvwxyz"

func init() {
	r = rand.New(rand.NewSource(time.Now().UnixNano()))
}

func RandomInt(min, max int64) int64 {
	return min + rand.Int63n(max-min+1)
}

func RandomString(n int) string {
	var stringBuilder strings.Builder
	lenA := len(alphabet)

	for i := 0; i < n; i++ {
		c := alphabet[r.Intn(lenA)]
		stringBuilder.WriteByte(c)
	}

	return stringBuilder.String()
}

func RandomOwner() string {
	return RandomString(8)
}

func RandomBalance() int64 {
	return RandomInt(0, 1000)
}

func RandomCurrency() string {
	currencies := []string{"BRL", "EUR", "USD", "JPY"}
	lenC := len(currencies)

	return currencies[r.Intn(lenC)]
}
