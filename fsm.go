package paymentmanager

// TransitionEvent es lo que mueve un pago de un estado a otro. Es un tipo propio para que un
// nombre de evento publicado (EventPaymentPaid) no compile aquí.
// Ejemplo: next, err := Transition(StatusPending, EventPay)
type TransitionEvent string

// Eventos de la máquina de estados del pago.
const (
	EventPay           TransitionEvent = "PAY"
	EventFail          TransitionEvent = "FAIL"
	EventCancel        TransitionEvent = "CANCEL"
	EventExpire        TransitionEvent = "EXPIRE"
	EventRefundPartial TransitionEvent = "REFUND_PARTIAL"
	EventRefundTotal   TransitionEvent = "REFUND_TOTAL"
)

// transition es una fila de la tabla: (estado, evento) -> estado siguiente.
// Slice, nunca map (AGENTS.md); ocho filas, escaneo lineal.
type transition struct {
	from  string
	event TransitionEvent
	to    string
}

var transitions = []transition{
	{StatusPending, EventPay, StatusPaid},
	{StatusPending, EventFail, StatusFailed},
	{StatusPending, EventCancel, StatusCancelled},
	{StatusPending, EventExpire, StatusExpired},
	{StatusPaid, EventRefundPartial, StatusPartiallyRefunded},
	{StatusPaid, EventRefundTotal, StatusRefunded},
	{StatusPartiallyRefunded, EventRefundPartial, StatusPartiallyRefunded},
	{StatusPartiallyRefunded, EventRefundTotal, StatusRefunded},
}

// Transition devuelve el estado al que lleva event desde current, o
// ErrInvalidTransition.
// Ejemplo: next, err := Transition(StatusPaid, EventRefundTotal)
func Transition(current string, event TransitionEvent) (string, error) {
	for _, t := range transitions {
		if t.from == current && t.event == event {
			return t.to, nil
		}
	}
	return "", ErrInvalidTransition
}
