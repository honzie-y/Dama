package middleware

import (
	"github.com/honzie-y/horse-coin/backend/models"
)

type WSMiddleware func(message models.IncomingMessage, next func() models.UpdateMessage) models.UpdateMessage

type WSMiddlewareChain struct {
	middlewares []WSMiddleware
}

func NewWSMiddleWareChain(middlewares ...WSMiddleware) *WSMiddlewareChain {
	return &WSMiddlewareChain{middlewares: middlewares}
}


func (c *WSMiddlewareChain) Execute(message models.IncomingMessage, finalHandler func(models.IncomingMessage) models.UpdateMessage) models.UpdateMessage {
	var buildChain func(index int) func() models.UpdateMessage

	buildChain = func(index int) func() models.UpdateMessage {
		if index >= len(c.middlewares) {
			return func() models.UpdateMessage {
				return finalHandler(message)
			}
		}

		return func() models.UpdateMessage {
			return c.middlewares[index](message, buildChain(index+1))
		}
	}

	return buildChain(0)()
}