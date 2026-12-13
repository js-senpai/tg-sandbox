package runtime

import (
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

func TestDatabasePathBoundary(t *testing.T){
 dir:=t.TempDir()
 open:=func(path string)error{h,err:=Open(path,"123456:local_test",controlKey);if h!=nil{h.Close()};return err}
 db:=filepath.Join(dir,"valid.sqlite")
 if err:=open(db);err!=nil{t.Fatal(err)}
 stat,err:=os.Stat(db);if err!=nil||!stat.Mode().IsRegular(){t.Fatal("missing regular database",err)}
 if runtime.GOOS!="windows"&&stat.Mode().Perm()!=0600{t.Fatal("database mode",stat.Mode())}
 if err:=open(db);err!=nil{t.Fatal("reopen",err)}
 if err:=open(dir);err==nil{t.Fatal("directory accepted")}
 t.Run("existing public permissions",func(t *testing.T){
  if runtime.GOOS=="windows"{t.Skip("POSIX mode not an ACL check")}
  if err:=os.Chmod(db,0644);err!=nil{t.Fatal(err)}
  if err:=open(db);err==nil{t.Fatal("public database accepted")}
  stat,err:=os.Stat(db);if err!=nil||stat.Mode().Perm()!=0644{t.Fatal("existing file modified",err)}
  if err:=os.Chmod(db,0600);err!=nil{t.Fatal(err)}
 })
 t.Run("leaf symlink",func(t *testing.T){
  link:=filepath.Join(dir,"link.sqlite")
  if err:=os.Symlink(db,link);err!=nil{t.Skip("symlinks unavailable: "+err.Error())}
  if err:=open(link);err==nil{t.Fatal("symlink accepted")}
 })
 for _,suffix:=range []string{"-journal","-wal","-shm"}{
  t.Run("sidecar "+suffix,func(t *testing.T){
   path:=db+suffix
   if err:=os.Mkdir(path,0700);err!=nil{t.Fatal(err)}
   defer os.Remove(path)
   if err:=open(db);err==nil{t.Fatal("non-regular sidecar accepted")}
  })
 }
 t.Run("sidecar symlink",func(t *testing.T){
  target:=filepath.Join(dir,"unrelated")
  if err:=os.WriteFile(target,[]byte("fixture"),0600);err!=nil{t.Fatal(err)}
  sidecar:=db+"-journal"
  if err:=os.Symlink(target,sidecar);err!=nil{t.Skip("symlinks unavailable: "+err.Error())}
  defer os.Remove(sidecar)
  if err:=open(db);err==nil{t.Fatal("sidecar symlink accepted")}
  raw,err:=os.ReadFile(target);if err!=nil||string(raw)!="fixture"{t.Fatal("unrelated file modified",err)}
 })
}
