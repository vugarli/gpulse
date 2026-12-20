package sim

import "context"

type Sink interface {
	Send(stx context.Context, obj interface{}) error
}
