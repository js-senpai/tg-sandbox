package main

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "flag"
 "fmt"
 "log"
 "net"
 "net/http"
 "os"
 "os/signal"
 "syscall"
 "time"

 sandbox "github.com/js-senpai/tg-sandbox/internal/runtime"
)
func secret()string{var b [24]byte;if _,err:=rand.Read(b[:]);err!=nil{log.Fatal(err)};return hex.EncodeToString(b[:])}
func main(){
 port:=flag.Int("port",7777,"Loopback HTTP port (0 selects a free port)");jsonOutput:=flag.Bool("json",false,"Emit a single machine-readable startup record");dbPath:=flag.String("db","","Optional persistent SQLite file");flag.Parse()
 listener,err:=net.Listen("tcp4",fmt.Sprintf("127.0.0.1:%d",*port));if err!=nil{log.Fatal(err)}
 token:="123456:"+secret();key:=secret()
 addr:=listener.Addr().String()
 var h http.Handler=sandbox.New(token,key)
 if *dbPath!=""{persistent,e:=sandbox.Open(*dbPath,token,key);if e!=nil{log.Fatal("Unable to open sandbox database: ",e)};h=persistent}
 if closer,ok:=h.(interface{Close()error});ok{defer closer.Close()}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 server:=&http.Server{Handler:http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.Host!=addr&&r.Host!=fmt.Sprintf("localhost:%d",listener.Addr().(*net.TCPAddr).Port){http.Error(w,"Invalid host",http.StatusForbidden);return};h.ServeHTTP(w,r)}),ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:60*time.Second,BaseContext:func(net.Listener)context.Context{return ctx},IdleTimeout:30*time.Second,MaxHeaderBytes:16384}
 if *jsonOutput { if err:=json.NewEncoder(os.Stdout).Encode(map[string]any{"protocol_version":1,"api_root":"http://"+addr,"bot_token":token,"control_key":key});err!=nil{log.Fatal(err)} } else {fmt.Printf("TG Sandbox pre-alpha\nStudio: http://%s/studio/\nBot API root: http://%s\nSynthetic bot token: %s\nLocal control key: %s\n",addr,addr,token,key)}
 go func(){<-ctx.Done();c,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();_ = server.Shutdown(c)}()
 if err:=server.Serve(listener);err!=nil&&err!=http.ErrServerClosed{log.Fatal(err)}
}

