package main
import(
 "context"
 "encoding/json"
 "net/http"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)
func TestRejectNonLoopback(t *testing.T){
 for _,a:=range []string{"0.0.0.0:0","[::]:0","localhost:0","example.com:0"}{
  l,err:=listenLocal(a);if err==nil{l.Close();t.Fatalf("accepted %s",a)}
 }
}
func TestBootstrapDoesNotOverwrite(t *testing.T){
 p:=filepath.Join(t.TempDir(),"bootstrap.json")
 if err:=writeBootstrap(p,bootstrap{URL:"test"});err!=nil{t.Fatal(err)}
 if err:=writeBootstrap(p,bootstrap{URL:"replacement"});err==nil{t.Fatal("overwrote file")}
 b,err:=os.ReadFile(p);if err!=nil{t.Fatal(err)}
 var manifest bootstrap;if json.Unmarshal(b,&manifest)!=nil||manifest.URL!="test"{t.Fatal("file changed")}
 if runtime.GOOS!="windows"{fi,err:=os.Stat(p);if err!=nil||fi.Mode().Perm()!=0600{t.Fatal("bootstrap permissions")}}
}
func TestLocalServerLifecycle(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 p:=filepath.Join(t.TempDir(),"bootstrap.json")
 done:=make(chan error,1);go func(){done<-run(ctx,"127.0.0.1:0",p)}()
 var b bootstrap
 deadline:=time.Now().Add(5*time.Second)
 for time.Now().Before(deadline){
  data,err:=os.ReadFile(p);if err==nil&&json.Unmarshal(data,&b)==nil&&b.URL!=""{break}
  select{case err:=<-done:t.Fatalf("server exited: %v",err);default:}
  time.Sleep(10*time.Millisecond)
 }
 if b.URL==""||b.BotToken==""||b.ControlToken==""||b.ProtocolVersion!=1{t.Fatal("missing bootstrap")}
 client:=&http.Client{Timeout:time.Second}
 r,err:=client.Get(b.URL+"/health");if err!=nil{t.Fatal(err)};r.Body.Close();if r.StatusCode!=200{t.Fatal("not ready")}
 cancel()
 select{case err:=<-done:if err!=nil{t.Fatal(err)};case <-time.After(6*time.Second):t.Fatal("server did not stop")}
}
