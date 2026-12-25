package zeuscore
import "testing"
func TestArithmeticSupport(t *testing.T) {
 cases:=[]struct{name,initial,want string;steps []ArithmeticStep}{
 {"inventory","24","26",[]ArithmeticStep{{"subtract","7"},{"add","9"}}},
 {"scan remaining","12000","7500",[]ArithmeticStep{{"subtract","4500"}}},
 {"scan percent","4500","75/2",[]ArithmeticStep{{"divide","12000"},{"multiply","100"}}},
 {"decimal precision","0.1","3/10",[]ArithmeticStep{{"add","0.2"}}},
 {"storage","2.5","2560",[]ArithmeticStep{{"multiply","1024"}}},
 {"combined","100","40",[]ArithmeticStep{{"subtract","20"},{"divide","2"}}},
 }
 for _,c:=range cases {t.Run(c.name,func(t *testing.T){got,err:=Calculate(c.initial,c.steps);if err!=nil||got!=c.want{t.Fatalf("got %q %v want %q",got,err,c.want)}})}
 for _,s:=range []ArithmeticStep{{"divide","0"},{"execute","1"},{"add","1e99"},{"add","1;2"}} {if _,err:=Calculate("1",[]ArithmeticStep{s});err==nil{t.Fatalf("accepted invalid step %v",s)}}
}
