package httpx

type HttpHandlerProvider interface {
	GetHandler() HandlerWithApi
}
