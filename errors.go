package paymentmanager

import "webtyp.com/fmt"
import "webtyp.com/model"

var (
	ErrNotFound            = model.NotFound("unknown payment")
	ErrRefundNotFound      = model.NotFound("no such refund")
	ErrMissingArgs         = model.Invalid("missing required arguments")
	ErrUnknownReference    = model.Invalid("unknown charge origin")
	ErrNotPayable          = model.Invalid("there is nothing to pay")
	ErrUnsupportedCurrency = model.Invalid("unsupported currency")
	ErrInvalidMethod       = model.Invalid("this channel does not accept that method")
	ErrInvalidTransition   = model.Invalid("that status change is not allowed")
	ErrRefundExceeds       = model.Invalid("refund amount exceeds what is left to refund")
	ErrIdTaken             = model.Conflict("id already used by another operation")
	ErrAlreadyPaid         = model.Conflict("already paid")
	ErrNotPaid             = model.Conflict("it has not been paid yet")
	ErrConflict            = model.Conflict("payment changed concurrently")
	ErrGatewayUnavailable  = model.Invalid("online payments are disabled")
	ErrGatewayFailed       = model.Invalid("gateway request failed")
	ErrAmountMismatch      = model.Invalid("gateway amount differs from the payment amount")
	ErrTerminalUnavailable = model.Invalid("no card terminal is set up")
	ErrNoTerminalDevice    = model.Invalid("no terminal device available")
	ErrTerminalFailed      = model.Invalid("terminal unreachable")
	ErrTerminalRequired    = model.Invalid("this charge must be paid by card on the terminal")
	ErrNotTerminal         = model.Invalid("not a terminal charge")
	ErrTokenMismatch       = model.Invalid("the return's token is not this payment's; nothing was changed")
)

const ErrCannotRead = model.Invalid("payment_manager: cannot read the request")

var (
	ErrTimeoutOutOfRange   = fmt.Err("a wait is negative or longer than the module allows, so the module did not start; use a value between 1 and the limit documented in Timeouts")
	ErrTerminalUnreachable = fmt.Err("the card machine did not answer, so nothing was charged by this module; charge it on the machine and press «pago realizado correctamente»")
	ErrPaymentNotPending   = fmt.Err("this payment is no longer pending, so it cannot be confirmed")
	ErrStillPending        = fmt.Err("the machine has not finished yet; asking again shortly")
)
