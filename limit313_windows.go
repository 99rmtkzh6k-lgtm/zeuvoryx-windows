package main

import "bytes"

type limit313 struct{b bytes.Buffer;overflow bool}
func(w *limit313)Write(p []byte)(int,error){n:=(4<<20)-w.b.Len();if n<len(p){w.overflow=true;if n>0{_,_=w.b.Write(p[:n])}}else{_,_=w.b.Write(p)};return len(p),nil}
