//go:build ignore

// Inspect DWARF line records, without executing the candidate binary.
// A zero count is not proof that no declarations, constants or data from a
// source file contributed to the binary, and is not a license determination.
package main

import (
 "debug/dwarf"
 "debug/elf"
 "debug/macho"
 "debug/pe"
 "fmt"
 "io"
 "os"
 "sort"
 "strconv"
 "strings"
)

type target struct {
 path string
 markers []int
 rows map[int]int
 names map[string]bool
}

func inspect(d *dwarf.Data, targets []*target) error {
 r:=d.Reader()
 units:=0
 for {
  e,err:=r.Next();if err!=nil{return err};if e==nil{break}
  if e.Tag!=dwarf.TagCompileUnit{r.SkipChildren();continue}
  lr,err:=d.LineReader(e);if err!=nil{return err}
  if lr!=nil{
   units++
   for {
    var line dwarf.LineEntry
    err:=lr.Next(&line);if err==io.EOF{break};if err!=nil{return err}
    if line.EndSequence||line.File==nil{continue}
    name:=strings.ReplaceAll(line.File.Name,"\\","/")
    for _,t:=range targets{
     if name==t.path||strings.HasSuffix(name,"/"+t.path){t.rows[line.Line]++;t.names[name]=true}
    }
   }
  }
  r.SkipChildren()
 }
 if units==0{return fmt.Errorf("no DWARF line tables")}
 fmt.Printf("compilation units with line tables: %d\n",units)
 for _,t:=range targets{
  if len(t.names)>1{return fmt.Errorf("ambiguous source suffix: %s",t.path)}
  lines:=[]int{};n:=0
  for l,c:=range t.rows{lines=append(lines,l);n+=c};sort.Ints(lines)
  fmt.Printf("%s rows=%d distinct=%d",t.path,n,len(lines))
  if len(lines)>0{fmt.Printf(" range=%d-%d",lines[0],lines[len(lines)-1])}
  for name:=range t.names{fmt.Printf(" matched=%s",name)};fmt.Println()
  for _,m:=range t.markers{
   lo,hi,window:=-1,-1,0
   for _,l:=range lines{if l<m{lo=l};if l>=m&&hi<0{hi=l};if l>=m-20&&l<=m+20{window+=t.rows[l]}}
   fmt.Printf(" marker=%d exact=%d window=%d nearest=%d/%d\n",m,t.rows[m],window,lo,hi)
  }
 }
 return nil
}

func run(args []string) error {
 if len(args)<3{return fmt.Errorf("usage: review-linked-lines.go elf|macho|pe binary source-suffix[@line,line] ...")}
 targets:=[]*target{}
 for _,spec:=range args[2:]{
  path,raw,has:=strings.Cut(spec,"@")
  if path==""||!strings.Contains(path,"/"){return fmt.Errorf("use a package-relative source suffix")}
  t:=&target{path:path,rows:map[int]int{},names:map[string]bool{}}
  if has{for _,s:=range strings.Split(raw,","){m,err:=strconv.Atoi(s);if err!=nil||m<1{return fmt.Errorf("invalid marker line")};t.markers=append(t.markers,m)}}
  targets=append(targets,t)
 }
 var d *dwarf.Data;var err error
 switch args[0]{
 case "elf":f,e:=elf.Open(args[1]);if e!=nil{return e};defer f.Close();d,err=f.DWARF()
 case "macho":f,e:=macho.Open(args[1]);if e!=nil{return e};defer f.Close();d,err=f.DWARF()
 case "pe":f,e:=pe.Open(args[1]);if e!=nil{return e};defer f.Close();d,err=f.DWARF()
 default:return fmt.Errorf("unknown executable format")
 }
 if err!=nil{return err};return inspect(d,targets)
}
func main(){if err:=run(os.Args[1:]);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
