package runtime

import (
 "errors"
 "os"
 "runtime"
)

// These checks reject unsafe pre-existing leaves. The caller must still
// control the containing directory: SQLite reopens paths and creates sidecars.
func privateDatabaseInfo(info os.FileInfo)error{
 if !info.Mode().IsRegular(){return errors.New("database or sidecar is not a regular file")}
 if runtime.GOOS!="windows"&&info.Mode().Perm()&0077!=0{return errors.New("database or sidecar must have private permissions (0600)")}
 return nil
}
func checkDatabaseSidecars(path string)error{
 for _,suffix:=range []string{"-journal","-wal","-shm"}{
  info,err:=os.Lstat(path+suffix)
  if errors.Is(err,os.ErrNotExist){continue}
  if err!=nil{return err}
  if err=privateDatabaseInfo(info);err!=nil{return err}
 }
 return nil
}
func prepareDatabaseFile(path string)error{
 if err:=checkDatabaseSidecars(path);err!=nil{return err}
 before,err:=os.Lstat(path)
 var file *os.File
 if errors.Is(err,os.ErrNotExist){
  file,err=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_RDWR,0600)
 }else{
  if err!=nil{return err}
  if err=privateDatabaseInfo(before);err!=nil{return err}
  file,err=os.OpenFile(path,os.O_RDWR,0600)
 }
 if err!=nil{return err}
 defer file.Close()
 opened,err:=file.Stat();if err!=nil{return err}
 if err=privateDatabaseInfo(opened);err!=nil{return err}
 after,err:=os.Lstat(path);if err!=nil{return err}
 if err=privateDatabaseInfo(after);err!=nil{return err}
 if !os.SameFile(opened,after)||before!=nil&&!os.SameFile(before,opened){return errors.New("database file changed during open")}
 return checkDatabaseSidecars(path)
}
