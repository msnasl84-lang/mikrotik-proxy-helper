package coreadapter

import (
 "context"
)

// Hiddify is an experimental offline builder, not a registered runtime.
// Its shared sing-box schema is deliberately restricted to the existing
// plain VLESS subset. Exact Hiddify release validation is still mandatory.
type Hiddify struct{}

func (Hiddify) BuildVLESS(ctx context.Context, raw string, port int) ([]byte,error) {
 return (SingBox{}).BuildVLESS(ctx,raw,port)
}
