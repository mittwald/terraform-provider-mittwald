package valueutil

import (
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/types"
	. "github.com/onsi/gomega"
	"testing"
)

func TestStringPtrOrNil(t *testing.T) {
	g := NewWithT(t)

	g.Expect(StringPtrOrNil(types.StringNull())).To(BeNil())
	g.Expect(StringPtrOrNil(types.StringUnknown())).To(BeNil())
	g.Expect(StringPtrOrNil(types.StringValue(""))).To(HaveValue(Equal("")))
	g.Expect(StringPtrOrNil(types.StringValue("foo"))).To(HaveValue(Equal("foo")))
}

func TestStringerOrNullAcceptsStringer(t *testing.T) {
	g := NewWithT(t)
	u := uuid.New()
	s := StringerOrNull(u)

	g.Expect(s.IsNull()).To(BeFalse())
	g.Expect(s.ValueString()).To(Equal(u.String()))
}

func TestStringerOrNullAcceptsNil(t *testing.T) {
	g := NewWithT(t)
	s := StringerOrNull(nil)

	g.Expect(s.IsNull()).To(BeTrue())
}

func TestStringerOrNullAcceptsNilInterface(t *testing.T) {
	g := NewWithT(t)
	u := (*uuid.UUID)(nil)
	s := StringerOrNull(u)

	g.Expect(s.IsNull()).To(BeTrue())
}
