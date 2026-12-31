package paymentmanager

// TerminalNotAnswering en Payment.TerminalState: la máquina no contestó al enviarle el cobro; el pago
// queda pendiente y la pantalla ofrece confirmarlo a mano.
// Ejemplo: if pay.TerminalState == TerminalNotAnswering { offerManualConfirmation() }
const TerminalNotAnswering = "not_answering"

const (
	StatusStarted    = "started"
	ReconcilePending = "pending"
	ReconcileDone    = "done"
)

// QueryPayment y QueryStatus son los parámetros de la query con que la ruta de retorno de la pasarela devuelve al cliente a la app.
const (
	QueryPayment = "payment"
	QueryStatus  = "status"
)
