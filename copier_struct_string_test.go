package copier_test

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"testing"

	copier "github.com/civet148/go-copier"
)

type JSONAddress struct {
	City string `json:"city"`
	Zip  int    `json:"zip"`
}

type JSONSrc struct {
	Address  JSONAddress  `json:"address"`
	PtrAddr  *JSONAddress `json:"ptr_addr"`
	TextAddr JSONAddress  `json:"-"`
}

type JSONDst struct {
	Address  string
	PtrAddr  string
	RawPtr   *string
	TextAddr JSONAddress
}

func TestStructJSONToString(t *testing.T) {
	src := JSONSrc{
		Address: JSONAddress{City: "Shanghai", Zip: 200000},
		PtrAddr: &JSONAddress{City: "Beijing", Zip: 100000},
	}

	var dst JSONDst
	if err := copier.Copy(&dst, &src); err != nil {
		t.Fatal(err)
	}

	var addr JSONAddress
	if err := json.Unmarshal([]byte(dst.Address), &addr); err != nil {
		t.Fatalf("dst.Address is not valid JSON: %q, err=%v", dst.Address, err)
	}
	if addr.City != "Shanghai" || addr.Zip != 200000 {
		t.Fatalf("unexpected address: %+v", addr)
	}

	var ptrAddr JSONAddress
	if err := json.Unmarshal([]byte(dst.PtrAddr), &ptrAddr); err != nil {
		t.Fatalf("dst.PtrAddr is not valid JSON: %q, err=%v", dst.PtrAddr, err)
	}
	if ptrAddr.City != "Beijing" || ptrAddr.Zip != 100000 {
		t.Fatalf("unexpected ptr address: %+v", ptrAddr)
	}
}

func TestStringToStructJSON(t *testing.T) {
	type StringSrc struct {
		Address  string
		PtrAddr  string
		RawPtr   string
		TextAddr string
	}
	type StructDst struct {
		Address  JSONAddress
		PtrAddr  *JSONAddress
		RawPtr   *JSONAddress
		TextAddr JSONAddress
	}

	src := StringSrc{
		Address:  `{"city":"Shenzhen","zip":518000}`,
		PtrAddr:  `{"city":"Guangzhou","zip":510000}`,
		RawPtr:   `{"city":"Hangzhou","zip":310000}`,
		TextAddr: `{"city":"Chengdu","zip":610000}`,
	}
	d := StructDst{RawPtr: &JSONAddress{}}
	if err := copier.Copy(&d, &src); err != nil {
		t.Fatal(err)
	}

	if d.Address.City != "Shenzhen" || d.Address.Zip != 518000 {
		t.Fatalf("unexpected Address: %+v", d.Address)
	}
	if d.PtrAddr == nil || d.PtrAddr.City != "Guangzhou" || d.PtrAddr.Zip != 510000 {
		t.Fatalf("unexpected PtrAddr: %+v", d.PtrAddr)
	}
	if d.RawPtr == nil || d.RawPtr.City != "Hangzhou" || d.RawPtr.Zip != 310000 {
		t.Fatalf("unexpected RawPtr: %+v", d.RawPtr)
	}
	if d.TextAddr.City != "Chengdu" || d.TextAddr.Zip != 610000 {
		t.Fatalf("unexpected TextAddr: %+v", d.TextAddr)
	}
}

type valueStringer struct {
	City string
}

func (v valueStringer) String() string {
	return "value:" + v.City
}

type pointerStringer struct {
	City string
}

func (p *pointerStringer) String() string {
	return "pointer:" + p.City
}

type stringerDst struct {
	Value   string
	Pointer string
}

func TestStructStringerHasPriority(t *testing.T) {
	src := struct {
		Value   valueStringer
		Pointer pointerStringer
	}{
		Value:   valueStringer{City: "A"},
		Pointer: pointerStringer{City: "B"},
	}

	var dst stringerDst
	if err := copier.Copy(&dst, src); err != nil {
		t.Fatal(err)
	}
	if dst.Value != "value:A" {
		t.Fatalf("value stringer not used, got %q", dst.Value)
	}
	if dst.Pointer != "pointer:B" {
		t.Fatalf("pointer stringer not used, got %q", dst.Pointer)
	}
}

type stringerAndValuer struct {
	Name string
}

func (s stringerAndValuer) String() string {
	return "stringer:" + s.Name
}

func (s stringerAndValuer) Value() (driver.Value, error) {
	return []byte("valuer:" + s.Name), nil
}

type valuerOnly struct {
	Name string
}

func (v valuerOnly) Value() (driver.Value, error) {
	return []byte("valuer:" + v.Name), nil
}

type pointerValuerOnly struct {
	Name string
}

func (v *pointerValuerOnly) Value() (driver.Value, error) {
	return "pointer-valuer:" + v.Name, nil
}

type rawValuer []byte

func (r rawValuer) Value() (driver.Value, error) {
	return []byte(r), nil
}

func TestStructToStringPriority(t *testing.T) {
	t.Run("Stringer before Valuer", func(t *testing.T) {
		src := struct {
			Field stringerAndValuer
		}{Field: stringerAndValuer{Name: "n"}}
		var dst struct{ Field string }
		if err := copier.Copy(&dst, src); err != nil {
			t.Fatal(err)
		}
		if dst.Field != "stringer:n" {
			t.Fatalf("got %q, want %q", dst.Field, "stringer:n")
		}
	})

	t.Run("Valuer []byte before JSON", func(t *testing.T) {
		src := struct {
			Field valuerOnly
		}{Field: valuerOnly{Name: "n"}}
		var dst struct{ Field string }
		if err := copier.Copy(&dst, src); err != nil {
			t.Fatal(err)
		}
		if dst.Field != "valuer:n" {
			t.Fatalf("got %q, want %q", dst.Field, "valuer:n")
		}
	})

	t.Run("pointer receiver Valuer on non-addressable source", func(t *testing.T) {
		src := struct {
			Field pointerValuerOnly
		}{Field: pointerValuerOnly{Name: "n"}}
		var dst struct{ Field string }
		if err := copier.Copy(&dst, src); err != nil {
			t.Fatal(err)
		}
		if dst.Field != "pointer-valuer:n" {
			t.Fatalf("got %q, want %q", dst.Field, "pointer-valuer:n")
		}
	})

	t.Run("named byte slice Valuer value", func(t *testing.T) {
		src := struct {
			Field rawValuer
		}{Field: rawValuer("raw-value")}
		var dst struct{ Field string }
		if err := copier.Copy(&dst, src); err != nil {
			t.Fatal(err)
		}
		if dst.Field != "raw-value" {
			t.Fatalf("got %q, want %q", dst.Field, "raw-value")
		}
	})
}

func TestSQLNullStringStructStringRoundTrip(t *testing.T) {
	type Src struct {
		Value sql.NullString
	}
	type Dst struct {
		Value string
	}
	src := Src{Value: sql.NullString{String: "hello", Valid: true}}
	var str Dst
	if err := copier.Copy(&str, &src); err != nil {
		t.Fatal(err)
	}
	if str.Value != "hello" {
		t.Fatalf("got %q, want %q", str.Value, "hello")
	}

	var back Src
	if err := copier.Copy(&back, &str); err != nil {
		t.Fatal(err)
	}
	if !back.Value.Valid || back.Value.String != "hello" {
		t.Fatalf("unexpected round trip value: %+v", back.Value)
	}
}

func TestStructStringWithDeepCopy(t *testing.T) {
	type Src struct {
		Address JSONAddress
		Raw     string
	}
	type Dst struct {
		Address string
		Raw     JSONAddress
	}
	src := Src{
		Address: JSONAddress{City: "Xiamen", Zip: 361000},
		Raw:     `{"city":"Nanjing","zip":210000}`,
	}

	var dst Dst
	if err := copier.CopyWithOption(&dst, &src, copier.Option{DeepCopy: true}); err != nil {
		t.Fatal(err)
	}

	var addr JSONAddress
	if err := json.Unmarshal([]byte(dst.Address), &addr); err != nil {
		t.Fatal(err)
	}
	if addr.City != "Xiamen" || addr.Zip != 361000 {
		t.Fatalf("unexpected address: %+v", addr)
	}
	if dst.Raw.City != "Nanjing" || dst.Raw.Zip != 210000 {
		t.Fatalf("unexpected raw: %+v", dst.Raw)
	}
}
