package main

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "log"
 "net"
 "net/http"
 "os"
 "os/signal"
 "syscall"
 "time"

 "github.com/js-senpai/tg-sandbox/internal/sandbox"
)

type bootstrap struct{
 URL string `json:"url"`
 BotToken string `json:"bot_token"`
 ControlToken string `json:"control_token"`
 ChatID int64 `json:"chat_id"`
 ProtocolVersion int `json:"protocol_version"`
}
func secret()(string,error){var b [24]byte;_,err:=rand.Read(b[:]);return hex.EncodeToString(b[:]),err}
func listenLocal(address string)(net.Listener,error){
 host,_,err:=net.SplitHostPort(address)
 if err!=nil{return nil,errors.New("listen must be a numeric loopback address and port")}
 ip:=net.ParseIP(host)
 if ip==nil||!ip.IsLoopback(){return nil,errors.New("only numeric loopback listeners are permitted")}
 return net.Listen("tcp",address)
}
func writeBootstrap(path string,b bootstrap)error{
 if path==""{return errors.New("bootstrap-file is required")}
 f,err:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
 if err!=nil{return fmt.Errorf("create private bootstrap file: %w",err)}
 err=json.NewEncoder(f).Encode(b)
 closeErr:=f.Close()
 if err!=nil{return err};return closeErr
}
func run(ctx context.Context,address,path string)error{
 if path==""{return errors.New("bootstrap-file is required")}
 l,err:=listenLocal(address);if err!=nil{return err};defer l.Close()
 a,err:=secret();if err!=nil{return err};b,err:=secret();if err!=nil{return err}
 manifest:=bootstrap{URL:"http://"+l.Addr().String(),BotToken:"1:tg_sandbox_"+a,ControlToken:b,ChatID:sandbox.ChatID,ProtocolVersion:1}
 handler,err:=sandbox.New(manifest.BotToken,manifest.ControlToken);if err!=nil{return err}
 srv:=&http.Server{Handler:handler,ReadHeaderTimeout:5*time.Second,ReadTimeout:10*time.Second,WriteTimeout:10*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16<<10,ErrorLog:log.New(io.Discard,"",0)}
 // The listener is already bound; the file is the explicit credential handoff.
 if err:=writeBootstrap(path,manifest);err!=nil{return err}
 done:=make(chan error,1);go func(){done<-srv.Serve(l)}()
 select{
 case err:=<-done:if errors.Is(err,http.ErrServerClosed){return nil};return err
 case <-ctx.Done():
  shutdown,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
  if err:=srv.Shutdown(shutdown);err!=nil{_ = srv.Close();return err}
  err:=<-done;if errors.Is(err,http.ErrServerClosed){return nil};return err
 }
}
func main(){
 address:=flag.String("listen","127.0.0.1:0","numeric loopback address and port")
 path:=flag.String("bootstrap-file","","new private file for synthetic credentials")
 flag.Parse()
 if flag.NArg()!=0{fmt.Fprintln(os.Stderr,"unexpected arguments");os.Exit(2)}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 if err:=run(ctx,*address,*path);err!=nil{fmt.Fprintln(os.Stderr,"sandbox:",err);os.Exit(1)}
}
