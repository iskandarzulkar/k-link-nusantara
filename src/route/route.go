package route

import "github.com/labstack/echo/v4"

func RouteInit(e *echo.Group) {
	RoAdmin(e)
	RoMember(e)
	RoProduct(e)
	RoOrder(e)
	RoInvoice(e)
	RoAktivasi(e)
}
