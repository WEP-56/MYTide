//go:build android

package androidmedia

import (
	"context"
	"github.com/egoist/mygo"
	"time"
)

func Call(method string, args any) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return mygo.Native("mytidemedia").Call(ctx, method, args, nil)
}
