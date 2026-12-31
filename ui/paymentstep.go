package ui

import (
	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/widget"

	. "webtyp.com/dom"
	. "webtyp.com/html"

	paymentmanager "github.com/veltylabs/payment_manager"
)

// NamePaymentStep es la identidad de widget del paso de pago.
const NamePaymentStep = widget.Name("paymentstep")

const (
	PartAmount  = widget.Part("amount")
	PartError   = widget.Part("error")
	PartBody    = widget.Part("body")
	PartPay     = widget.Part("pay")
	PartActions = widget.Part("actions") // fila del botón: alineado al inicio, como el resto del formulario
	PartInput   = widget.Part("input")
)

var (
	clsStepRoot    = NamePaymentStep.Root()
	clsStepAmount  = NamePaymentStep.Class(PartAmount)
	clsStepError   = NamePaymentStep.Class(PartError)
	clsStepBody    = NamePaymentStep.Class(PartBody)
	clsStepPay     = NamePaymentStep.Class(PartPay)
	clsStepActions = NamePaymentStep.Class(PartActions)
)

// Textos fijos (claves en inglés; su español en lang.json).
const (
	textLoading      lang.Text = "Loading…"
	textNothingToPay lang.Text = "Nothing to pay"
	textCash         lang.Text = "Cash"
	textDebit        lang.Text = "Debit"
	textCredit       lang.Text = "Credit"
	textTransfer     lang.Text = "Transfer"
	textRegisterPay  lang.Text = "Register payment"
	textPayOnline    lang.Text = "Pay online"
	textWaitingCard  lang.Text = "Waiting for the card on the machine…"
	textConfirmNote  lang.Text = "Note"
	textConfirmPaid  lang.Text = "Payment made correctly"
)

const terminalPollMillis = 3000

// PaymentStep cobra una referencia. En mesón registra el pago con su medio; en
// online lleva al cliente a la pasarela. Lo incrusta, por ejemplo, el paso 6 de
// la reserva de appointment_booking.
type PaymentStep struct {
	Element // value embed — NEVER pointer

	Caller          router.Caller
	IDs             model.IDGenerator
	TenantID        string
	Channel         string // paymentmanager.ChannelCounter | paymentmanager.ChannelOnline
	ReferenceModule string
	ReferenceID     string
	ReturnTo        string                 // online: id de la pantalla (hash) a la que se vuelve
	OnPaid          func(paymentID string) // mesón: después de registrar el pago

	terminal bool
	amount   *SignalString
	errMsg   *SignalString
	body     *SignalNodes
	busy     *SignalBool
	method   string
}

func (s *PaymentStep) WidgetName() widget.Name { return NamePaymentStep }
func (s *PaymentStep) WidgetKind() widget.Kind { return widget.Form }

// Init prepara las señales y pide el monto. Llamarla de nuevo no hace nada.
func (s *PaymentStep) Init(_ Ctx) {
	if s.amount != nil {
		return
	}
	s.amount = NewString(lang.Translate(textLoading).String())
	s.errMsg = NewString("")
	s.body = NewNodes()
	s.busy = NewBool(false)
	s.method = paymentmanager.MethodCash
	s.loadCharge()
}

func (s *PaymentStep) Render() *Element {
	s.Init(nil)
	return Div().Set(clsStepRoot.AsAttr()).Child(
		P().Set(clsStepAmount.AsAttr()).BindText(s.amount),
		P().Set(clsStepError.AsAttr()).Attr("role", "alert").BindText(s.errMsg),
		Div().Set(clsStepBody.AsAttr()).BindChildren(s.body),
	)
}

func (s *PaymentStep) loadCharge() {
	charges := &paymentmanager.ChargeResultList{}
	s.Caller.Call(router.Operation{Module: paymentmanager.ModelName, Entity: (&paymentmanager.ChargeResult{}).ModelName(), Action: model.Read},
		&crud.ReadArgs{Filter: &paymentmanager.ChargeResult{ReferenceModule: s.ReferenceModule, ReferenceId: s.ReferenceID}}, charges,
		func(err error) {
			if err != nil || len(*charges) == 0 {
				s.amount.Set("")
				if err != nil {
					s.errMsg.Set(err.Error())
				}
				return
			}
			out := (*charges)[0]
			if !out.Payable {
				s.amount.Set(lang.Translate(textNothingToPay).String())
				return
			}
			s.terminal = out.Terminal
			s.amount.Set(paymentmanager.FormatAmount(out.Amount, out.Currency))
			if s.Channel == paymentmanager.ChannelOnline {
				s.body.Set([]*Element{s.payButton(textPayOnline, s.startOnline)})
				return
			}
			s.body.Set([]*Element{s.methodPicker(), s.payButton(textRegisterPay, s.registerCounter)})
		})
}

func (s *PaymentStep) methodPicker() *Element {
	picker := &segmentedcontrol.SegmentedControl{
		Options: []segmentedcontrol.Option{
			{Value: paymentmanager.MethodCash, Label: textCash},
			{Value: paymentmanager.MethodDebit, Label: textDebit},
			{Value: paymentmanager.MethodCredit, Label: textCredit},
			{Value: paymentmanager.MethodTransfer, Label: textTransfer},
		},
		Selected: s.method,
		OnChange: func(v string) { s.method = v },
	}
	return picker.Render()
}

func (s *PaymentStep) payButton(label lang.Text, run func()) *Element {
	btn := Button().Set(clsStepPay.AsAttr()).
		Attr("type", "button").
		BindState(widget.Busy, s.busy).
		Text(lang.Translate(label).String()).
		OnClick(func(Event) {
			if s.busy.Get() {
				return
			}
			s.busy.Set(true)
			s.errMsg.Set("")
			run()
		})
	return Div().Set(clsStepActions.AsAttr()).Child(btn)
}

func (s *PaymentStep) registerCounter() {
	if s.terminal && (s.method == paymentmanager.MethodDebit || s.method == paymentmanager.MethodCredit) {
		s.startTerminal()
		return
	}
	out := &paymentmanager.Payment{}
	args := &crud.CreateArgs{Records: []model.Model{&paymentmanager.Payment{
		Id:              s.IDs.NewID(),
		ReferenceModule: s.ReferenceModule,
		ReferenceId:     s.ReferenceID,
		Method:          s.method,
	}}}
	s.Caller.Call(router.Operation{Module: paymentmanager.ModelName, Entity: (&paymentmanager.Payment{}).ModelName(), Action: model.Create}, args, out, func(err error) {
		s.busy.Set(false)
		if err != nil {
			s.errMsg.Set(err.Error())
			return
		}
		if s.OnPaid != nil {
			s.OnPaid(out.Id)
		}
	})
}

func (s *PaymentStep) startTerminal() {
	out := &paymentmanager.Payment{}
	args := &crud.CreateArgs{Records: []model.Model{&paymentmanager.Payment{Id: s.IDs.NewID(), ReferenceModule: s.ReferenceModule, ReferenceId: s.ReferenceID, Method: s.method}}}
	s.Caller.Call(router.Operation{Module: paymentmanager.ModelName, Entity: (&paymentmanager.Payment{}).ModelName(), Action: model.Create}, args, out, func(err error) {
		if err != nil {
			s.busy.Set(false)
			s.errMsg.Set(err.Error())
			return
		}
		if out.TerminalState == paymentmanager.TerminalNotAnswering {
			s.offerManualConfirmation(out.Id)
			return
		}
		s.amount.Set(lang.Translate(textWaitingCard).String())
		s.pollTerminal(out.Id)
	})
}

// offerManualConfirmation reemplaza el botón de cobro cuando la máquina no contestó: quien cobra lo hace
// en la máquina y lo confirma aquí, con una nota.
func (s *PaymentStep) offerManualConfirmation(paymentID string) {
	s.busy.Set(false)
	s.errMsg.Set(lang.Translate(lang.Text(paymentmanager.ErrTerminalUnreachable.Error())).String())
	note := NewString("")
	confirm := func() { s.confirmByHand(paymentID, note.Get()) }
	s.body.Set([]*Element{
		Label().Text(lang.Translate(textConfirmNote).String()).Child(Input("text").Attr("name", "confirm-note").Bind(note)),
		s.payButton(textConfirmPaid, confirm),
	})
}

func (s *PaymentStep) confirmByHand(paymentID, note string) {
	args := &crud.CreateArgs{Records: []model.Model{&paymentmanager.PaymentManualConfirmation{Id: s.IDs.NewID(), PaymentId: paymentID, Note: note}}}
	s.Caller.Call(router.Operation{Module: paymentmanager.ModelName, Entity: (&paymentmanager.PaymentManualConfirmation{}).ModelName(), Action: model.Create}, args, &paymentmanager.PaymentManualConfirmation{}, func(err error) {
		s.busy.Set(false)
		if err != nil {
			s.errMsg.Set(err.Error())
			return
		}
		if s.OnPaid != nil {
			s.OnPaid(paymentID)
		}
	})
}

// pollTerminal consulta la máquina cada terminalPollMillis hasta que el pago deja de estar PENDING.
func (s *PaymentStep) pollTerminal(id string) {
	AfterFunc(terminalPollMillis, func() {
		rows := &paymentmanager.PaymentList{}
		s.Caller.Call(router.Operation{Module: paymentmanager.ModelName, Entity: (&paymentmanager.Payment{}).ModelName(), Action: model.Read}, &crud.ReadArgs{ID: id}, rows, func(err error) {
			var out paymentmanager.Payment
			if err == nil && len(*rows) > 0 {
				out = *(*rows)[0]
			}
			switch {
			case err != nil:
				s.busy.Set(false)
				s.errMsg.Set(err.Error())
			case out.Status == "" || out.Status == paymentmanager.StatusPending: // the server asks the machine in the background
				s.pollTerminal(id)
			case out.Status == paymentmanager.StatusPaid:
				s.busy.Set(false)
				if s.OnPaid != nil {
					s.OnPaid(out.Id)
				}
			default: // FAILED, CANCELLED, EXPIRED
				s.busy.Set(false)
				s.errMsg.Set(lang.Translate(lang.Text(out.Status)).String())
			}
		})
	})
}

func (s *PaymentStep) startOnline() {
	out := &paymentmanager.OnlinePaymentRequest{}
	args := &crud.CreateArgs{Records: []model.Model{&paymentmanager.OnlinePaymentRequest{
		Id:              s.IDs.NewID(),
		ReferenceModule: s.ReferenceModule,
		ReferenceId:     s.ReferenceID,
		ReturnUrl:       s.ReturnTo,
	}}}
	s.Caller.Call(router.Operation{Module: paymentmanager.ModelName, Entity: (&paymentmanager.OnlinePaymentRequest{}).ModelName(), Action: model.Create}, args, out, func(err error) {
		if err != nil {
			s.busy.Set(false)
			s.errMsg.Set(err.Error())
			return
		}
		if out.TokenField != "" {
			NavigatePost(out.RedirectUrl, []fmt.KeyValue{{Key: out.TokenField, Value: out.Token}})
			return
		}
		Navigate(out.RedirectUrl)
	})
}
