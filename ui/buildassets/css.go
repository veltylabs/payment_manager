package buildassets

import (
	"github.com/veltylabs/payment_manager/ui"
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// paymentStepCSS es el paso de pago: monto destacado, error visible, cuerpo en
// columna, el campo con la superficie de formulario y el botón al inicio (fila).
func paymentStepCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.PaymentStep{}).
		Root(widgetstyle.Stack(widgetstyle.Space3)).
		Part(ui.PartAmount, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartError, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartBody, widgetstyle.Stack(widgetstyle.Space3)).
		Part(ui.PartInput, widgetstyle.As(widgetstyle.Field), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.PadInline(widgetstyle.Space3), widgetstyle.ControlBox()).
		Part(ui.PartActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartPay, widgetstyle.Button(widgetstyle.Primary)).
		When(widget.Busy, ui.PartPay, widgetstyle.As(widgetstyle.Inactive)).
		Stylesheet()
}

// paymentsViewCSS es la pantalla Pagos: barra de acciones, mensaje, lista y detalle.
func paymentsViewCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.PaymentsView{}).
		Root(widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Pad(widgetstyle.Space4)).
		Part(ui.PartToolbar, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartMessage, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartDetail, widgetstyle.Stack(widgetstyle.Space3), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space4)).
		Part(ui.PartRefund, widgetstyle.Stack(widgetstyle.Space2)).
		Stylesheet()
}

// RenderCSS lo ejecuta sitec al construir: las dos hojas del paquete ui en una.
func RenderCSS() *css.Stylesheet { return css.NewStylesheet(paymentStepCSS(), paymentsViewCSS()) }
