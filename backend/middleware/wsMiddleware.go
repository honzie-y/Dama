package middleware

import (
	"github.com/honzie-y/horse-coin/backend/models"
)

type WSMiddleware func(message *models.IncomingMessage, next func() error) error

type WSMiddlewareChain struct {
	middlewares []WSMiddleware
}

func NewWSMiddleWareChain(middlewares ...WSMiddleware) *WSMiddlewareChain {
	return &WSMiddlewareChain{middlewares: middlewares}
}


func (c *WSMiddlewareChain) Execute(message *models.IncomingMessage, finalHandler func(*models.IncomingMessage) error) error {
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