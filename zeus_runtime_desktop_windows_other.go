//go:build windows && !amd64

package main

import (
 "context"
 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)
func newZeusDesktopBridge(ctx context.Context,store zeuscore.KnowledgeStore)(*zeusBridge,func()error){
 return newZeusBridgeWithMemory(ctx,nil,zeuscore.AsyncOptions{},store),func()error{return zeuscore.ErrRuntimePolicy}
}
