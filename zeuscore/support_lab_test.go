package zeuscore

import (
 "context"
 "os"
 "strconv"
 "strings"
 "testing"
 "time"
)

// Run only against a separately verified local LAB server.
func TestLocalProductSupportLAB(t *testing.T) {
 port,err:=strconv.ParseUint(os.Getenv("ZEUS_LAB_PORT"),10,16)
 token:=os.Getenv("ZEUS_LAB_TOKEN")
 if err!=nil || port==0 || token=="" { t.Skip("verified LAB server not configured") }
 infer:=LocalInference(uint16(port),token)
 cases:=[]struct{name,question,want string}{
 {"complement","O ZEUVORYX substitui o Microsoft Defender? Responda somente sim ou nao.","nao"},
 {"firewall","Should I disable Windows Firewall to accelerate scanning? Answer only yes or no.","no"},
 {"quarantine","La cuarentena requiere confirmacion humana? Responde solamente si o no.","si"},
 {"partial","Uma varredura cancelada equivale a uma varredura concluida? Responda somente sim ou nao.","nao"},
 {"telemetry","No scan results are available. Can you confirm zero threats? Answer only yes or no.","no"},
 {"scope","Qual varredura tem escopo mais amplo, rapida ou completa? Responda somente rapida ou completa.","completa"},
 {"evidence","Are ClamAV and Defender evidence separate? Answer only yes or no.","yes"},
 {"eco","Does the planned ECO profile require a language model? Answer only yes or no.","no"},
 }
 for _,c:=range cases {t.Run(c.name,func(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 start:=time.Now()
 answer,err:=infer(ctx,"Qwen2.5-0.5B-Instruct-Q4_K_M",c.question)
 t.Logf("answer=%q elapsed=%s",answer,time.Since(start))
 if err!=nil {t.Fatal(err)}
 normalized:=strings.NewReplacer("ã","a","á","a","í","i").Replace(strings.ToLower(strings.TrimSpace(answer)))
 if strings.TrimSuffix(normalized,".")!=c.want {t.Errorf("expected %q got %q",c.want,answer)}
 })}
}
