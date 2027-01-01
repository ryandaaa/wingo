//go:build windows && !amd64

package native

import "github.com/ryandaaa/wingo/internal/model"

type taskCounterSampler struct{}

func (*taskCounterSampler) sample(*model.ProcessSnapshot) {}
func (*taskCounterSampler) close()                        {}
