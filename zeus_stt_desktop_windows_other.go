//go:build windows && !amd64

package main

import "context"

func newZeusDesktopSTTService(ctx context.Context,allowed func()bool)*zeusSTTService{
 return newZeusSTTService(ctx,func(context.Context,string)zeusSTTReply{return zeusSTTReply{Status:"unavailable"}},allowed)
}
