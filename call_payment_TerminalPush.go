package paymentmanager

import "webtyp.com/crud"

// call_payment_terminal_push.go — WaitForReply
func (p *Payment) TerminalPush(a crud.CurrentUser, m *Module, key crud.IdempotencyKey) (crud.FieldsToSave, error) {
	src, _ := m.source(p.ReferenceModule)
	pushed, err := m.term.Push(TerminalPush{RequestId: p.Id, Device: src.Device, Amount: p.Amount, Currency: p.Currency, Method: p.Method, WaitSeconds: m.timeouts.TerminalPushSeconds})
	if err != nil {
		// Máquina apagada es una respuesta prevista: el pago queda pendiente y la pantalla ofrece confirmar a mano.
		p.TerminalState = TerminalNotAnswering
		return crud.Fields("terminal_state"), nil
	}
	p.ProviderToken = pushed.Token
	return crud.Fields("provider_token"), nil
}
