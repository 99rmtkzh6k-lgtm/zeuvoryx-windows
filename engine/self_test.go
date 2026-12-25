package engine
import("testing";"strings")
func TestSelfEmbeddedSignaturesNotCritical(t *testing.T){
 eicar:="X5O!P%@AP[4\\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*"
 b:=[]byte("MZ\x00"+strings.Repeat("-EncodedCommand Invoke-Expression ",5)+eicar)
 if f:=analyze("ZEUVORYX-copy.exe",b,"",nil);f!=nil{t.Fatalf("false positive: %+v",f)}
 if f:=analyze("ZEUVORYX-copy.exe",b,"known",map[string]string{"known":"IOC"});f==nil||f.Risk!=100{t.Fatal("IOC must override heuristic")}
 if f:=analyze("test.txt",[]byte(eicar),"",nil);f==nil||f.Risk!=100{t.Fatal("EICAR not detected")}
 if f:=analyze("invoice.pdf.ps1",[]byte("-EncodedCommand abc; Invoke-Expression xyz"),"",nil);f==nil||f.Risk<80{t.Fatal("script detection regression")}
}