package harness

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
)

// A method that a port gains has no fault until faults.go wraps it. The nil store below makes such
// a method panic instead of failing with the planted error.
func TestEveryStoreMethodCanFail(t *testing.T) {
	t.Parallel()
	planted := errors.New("planted")
	store := reflect.TypeFor[ports.Store]()
	for _, port := range []struct {
		methods reflect.Type
		wrap    func(*Faults) any
	}{
		{store, func(f *Faults) any { return faultyStore{f: f} }},
		{reflect.TypeFor[ports.GameTx](), func(f *Faults) any { return faultyTx{f: f} }},
	} {
		for m := range port.methods.Methods() {
			if port.methods == store && (m.Name == "Close" || m.Name == "Update") {
				continue
			}
			name := m.Name
			if _, both := store.MethodByName(m.Name); both && port.methods != store {
				name = "Tx" + name
			}
			t.Run(name, func(t *testing.T) {
				defer func() {
					if p := recover(); p != nil {
						t.Fatalf("faults.go does not wrap %s: %v", name, p)
					}
				}()
				f := &Faults{}
				f.Fail(name, planted)
				call := reflect.ValueOf(port.wrap(f)).MethodByName(m.Name)
				var args []reflect.Value
				for in := range call.Type().Ins() {
					if in == reflect.TypeFor[context.Context]() {
						args = append(args, reflect.ValueOf(t.Context()))
						continue
					}
					args = append(args, reflect.Zero(in))
				}
				var out []reflect.Value
				if call.Type().IsVariadic() {
					out = call.CallSlice(args)
				} else {
					out = call.Call(args)
				}
				if err, _ := out[len(out)-1].Interface().(error); !errors.Is(err, planted) {
					t.Errorf("%s returned %v, want the planted error", name, err)
				}
				if f.Fired(name) != 1 {
					t.Errorf("%s fired %d times", name, f.Fired(name))
				}
			})
		}
	}
}

func TestAnUnknownFaultPanics(t *testing.T) {
	t.Parallel()
	defer func() {
		if recover() == nil {
			t.Error("Fail took a name that no store method has")
		}
	}()
	(&Faults{}).Fail("SaveWrold", errors.New("planted"))
}
