package ptrutil

import (
	. "github.com/onsi/gomega"
	"testing"
)

func TestValueOrZero(t *testing.T) {
	g := NewWithT(t)

	g.Expect(ValueOrZero[string](nil)).To(Equal(""))
	g.Expect(ValueOrZero(To("foo"))).To(Equal("foo"))
	g.Expect(ValueOrZero[int](nil)).To(Equal(0))
}
