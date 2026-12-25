package main
import("context";"fmt";"os";"os/exec";"path/filepath";"strings";"syscall";"time";"github.com/zeuvoryx/zeuvoryx/behaviorwatch")
func behavior313()(map[string]any,error){return behavior313Context(context.Background())}
func behavior313Context(parent context.Context)(map[string]any,error){
 root:=os.Getenv("SystemRoot");if !filepath.IsAbs(root){return nil,fmt.Errorf("SystemRoot unavailable")}
 ctx,cancel:=context.WithTimeout(parent,20*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,filepath.Join(root,"System32","wevtutil.exe"),"qe","Microsoft-Windows-Sysmon/Operational","/q:*[System[(EventID=1 or EventID=11 or EventID=13) and TimeCreated[timediff(@SystemTime) <= 600000]]]","/f:xml","/c:500","/rd:true","/e:Events")
 cmd.WaitDelay=5*time.Second;cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true};var out limit313;cmd.Stdout=&out;cmd.Stderr=&out
 e:=cmd.Run()
 if ctx.Err()!=nil{return nil,fmt.Errorf("Consulta Sysmon interrompida: %w",ctx.Err())}
 if out.overflow{return nil,fmt.Errorf("Consulta Sysmon excedeu limite de 4 MiB; análise inconclusiva")}
 if e!=nil{if x,ok:=e.(*exec.ExitError);ok&&x.ExitCode()==15007{return nil,fmt.Errorf("Sysmon opcional: canal de eventos não encontrado (15007); cobertura Sysmon indisponível")};return nil,fmt.Errorf("Consulta Sysmon falhou (%v); canal/acesso não confirmados",e)}
 es,e:=behaviorwatch.Parse(strings.NewReader(out.b.String()));if e!=nil{return nil,e}
 return map[string]any{"events":len(es),"signals":behaviorwatch.Analyze(es),"coverage":"Até 500 eventos registrados em 10 minutos. Não é monitor residente nem prova de malware."},nil
}
func refreshClam313()(string,error){return ensureClam314(context.Background(),true)}
