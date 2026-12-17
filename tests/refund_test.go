package tests

import (
	"testing"

	paymentmanager "github.com/veltylabs/payment_manager"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/router"
)

// create sends one record through the loopback as u1, as the app does.
func create(m *paymentmanager.Module, rec model.Model, out model.Decodable) error {
	var callErr error
	crud.LoopbackActingAs(nil, "u1", m).Call(
		router.Operation{Module: paymentmanager.ModelName, Entity: rec.ModelName(), Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{rec}}, out, func(err error) { callErr = err })
	return callErr
}

// Una devolución en el mesón encuentra su pago y no puede pasar lo que queda por devolver.
func TestRefund_CounterRefundStaysWithinWhatWasPaid(t *testing.T) {
	m, err := newModule(t, nil, paymentmanager.Timeouts{})
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	var paid paymentmanager.Payment
	if err := create(m, &paymentmanager.Payment{Id: "p1", ReferenceModule: refModule, ReferenceId: "r1", Method: paymentmanager.MethodCash}, &paid); err != nil {
		t.Fatalf("pay: %v", err)
	}
	var refund paymentmanager.Refund
	if err := create(m, &paymentmanager.Refund{Id: "f1", PaymentId: "p1", Amount: 10000, Reason: "Cliente no asistió"}, &refund); err != nil {
		t.Fatalf("a refund of 10.000 out of 25.000 is recorded: %v", err)
	}
	if refund.Kind != paymentmanager.RefundKindManual {
		t.Errorf("a counter refund is manual: got %q", refund.Kind)
	}
	err = create(m, &paymentmanager.Refund{Id: "f2", PaymentId: "p1", Amount: 20000, Reason: "Otra devolución"}, &paymentmanager.Refund{})
	if model.FieldOf(err) != "amount" {
		t.Errorf("20.000 more than the 15.000 left is refused on amount: got %v", err)
	}
}
