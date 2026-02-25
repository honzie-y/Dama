package middleware

import ws "github.com/honzie-y/horse-coin/backend/transport/websocket"

type WSMiddleware func(message *ws.IncomingMessage, next func() error) error

type WSMiddlewareChain struct {
	middlewares []WSMiddleware
}

func NewWSMiddleWareChain(middlewares ...WSMiddleware) *WSMiddlewareChain {
	return &WSMiddlewareChain{middlewares: middlewares}
}


func (c *WSMiddlewareChain) Execute(message *ws.IncomingMessage, finalHandler func(*ws.IncomingMessage) error) error {
	var buildChain func(index int) func() error

	buildChain = func(index int) func() error {
		if index >= len(c.middlewares) {
			return func() error {
				return finalHandler(message)
			}
		}

		return func() error {
			return c.middlewares[index](message, buildChain(index+1))
		}
	}

	return buildChain(0)()
}