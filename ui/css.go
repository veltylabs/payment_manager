//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS es el paso de pago: monto destacado, error visible, cuerpo en
// columna, el campo con la superficie de formulario y el botón al inicio (fila).
func (s *PaymentStep) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(s).
		Root(widgetstyle.Stack(widgetstyle.Space3)).
		Part(PartAmount, widgetstyle.FontSize(widgetstyle.TextLg), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartError, widgetstyle.As(widgetstyle.DangerWash), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartBody, widgetstyle.Stack(widgetstyle.Space3)).
		Part(PartInput, widgetstyle.As(widgetstyle.Field), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.PadInline(widgetstyle.Space3), widgetstyle.ControlBox()).
		Part(PartActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartPay, widgetstyle.Button(widgetstyle.Primary)).
		When(widget.Busy, PartPay, widgetstyle.As(widgetstyle.Inactive)).
		Stylesheet()
}

// RenderCSS es la pantalla Pagos: barra de acciones, mensaje, lista y detalle.
func (v *PaymentsView) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(v).
		Root(widgetstyle.Stack(widgetstyle.Space4), widgetstyle.Pad(widgetstyle.Space4)).
		Part(PartToolbar, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartMessage, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartDetail, widgetstyle.Stack(widgetstyle.Space3), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space4)).
		Part(PartRefund, widgetstyle.Stack(widgetstyle.Space2)).
		Stylesheet()
}
