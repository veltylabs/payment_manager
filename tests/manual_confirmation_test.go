package tests

import (
	"testing"

	paymentmanager "github.com/veltylabs/payment_manager"
	"github.com/veltylabs/payment_manager/sandbox"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/router"
)

func TestManualConfirmation_PaysThePendingPayment(t *testing.T) {
	m, err := newModule(t, sandbox.NewTerminal(), paymentmanager.Timeouts{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	q := &callQueue{}
	if _, err := payTerminal(m, q); err != nil {
		t.Fatalf("payTerminal: %v", err)
	}
	caller := crud.LoopbackActingAsWithQueue(nil, "u1", q, m)

	var callErr error
	caller.Call(router.Operation{Module: paymentmanager.ModelName, Entity: (&paymentmanager.PaymentManualConfirmation{}).ModelName(), Action: model.Create},
		&crud.CreateArgs{Records: []model.Model{&paymentmanager.PaymentManualConfirmation{Id: "c1", PaymentId: "p1", Note: "seen on the machine"}}},
		&paymentmanager.PaymentManualConfirmation{}, func(err error) { callErr = err })
	if callErr != nil {
		t.Fatalf("confirm: %v", callErr)
	}

	rows := &paymentmanager.PaymentList{}
	caller.Call(router.Operation{Module: paymentmanager.ModelName, Entity: (&paymentmanager.Payment{}).ModelName(), Action: model.Read},
		&crud.ReadArgs{ID: "p1"}, rows, func(err error) { callErr = err })
	if callErr != nil || len(*rows) != 1 {
		t.Fatalf("read p1: %v (%d rows)", callErr, len(*rows))
	}
	if got := (*rows)[0].Status; got != paymentmanager.StatusPaid {
		t.Fatalf("a hand-confirmed payment is paid, got %q", got)
	}
}
