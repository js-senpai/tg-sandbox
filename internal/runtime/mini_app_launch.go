package runtime

import "net/http"

// Separate, ephemeral authorization from webhook destinations. This only
// approves a launch manifest; the runtime never fetches or opens the URL.
func(s *server)controlMiniAppAllow(w http.ResponseWriter,r *http.Request){
 switch r.Method{
 case "GET":
  s.mu.Lock();defer s.mu.Unlock()
  send(w,200,map[string]string{"url":s.miniAppAllowed},"")
 case "POST":
  var p struct{URL *string `json:"url"`}
  if !strictJSON(w,r,&p)||p.URL==nil||*p.URL!=""&&!validWebhookURL(*p.URL){fail(w,400,"Bad Request: invalid local Mini App destination");return}
  s.mu.Lock();defer s.mu.Unlock()
  s.miniAppAllowed=*p.URL
  send(w,200,map[string]string{"url":s.miniAppAllowed},"")
 default:fail(w,405,"Method not allowed")
 }
}

func miniAppTheme(scheme string)map[string]string{
 if scheme=="dark"{
  return map[string]string{"bg_color":"#17212b","text_color":"#ffffff","hint_color":"#8b9bab","link_color":"#64b5ef","button_color":"#2481cc","button_text_color":"#ffffff","secondary_bg_color":"#232e3c"}
 }
 return map[string]string{"bg_color":"#ffffff","text_color":"#17212b","hint_color":"#64748b","link_color":"#1677bd","button_color":"#2481cc","button_text_color":"#ffffff","secondary_bg_color":"#f1f5f9"}
}
func(s *server)miniAppLaunch(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{fail(w,405,"Method not allowed");return}
 var p struct{
  miniAppContext
  URL string `json:"url"`
  Platform *string `json:"platform"`
  ColorScheme *string `json:"color_scheme"`
  ViewportHeight *int `json:"viewport_height"`
  ViewportWidth *int `json:"viewport_width"`
 }
 if !strictJSON(w,r,&p)||!validWebhookURL(p.URL){fail(w,400,"Bad Request: invalid Mini App launch parameters");return}
 date,ok:=p.timestamp()
 if !ok{fail(w,400,"Bad Request: invalid Mini App launch context");return}
 platform,scheme,height,width:="web","light",640,390
 if p.Platform!=nil{platform=*p.Platform}
 if p.ColorScheme!=nil{scheme=*p.ColorScheme}
 if p.ViewportHeight!=nil{height=*p.ViewportHeight}
 if p.ViewportWidth!=nil{width=*p.ViewportWidth}
 switch platform{case "web","ios","android","tdesktop","macos":default:fail(w,400,"Bad Request: unsupported Mini App platform");return}
 if scheme!="light"&&scheme!="dark"||height<1||height>4096||width<1||width>4096{fail(w,400,"Bad Request: invalid Mini App viewport or color scheme");return}
 s.mu.Lock();defer s.mu.Unlock()
 if s.miniAppAllowed==""||s.miniAppAllowed!=p.URL{fail(w,403,"Forbidden: Mini App destination is not authorized");return}
 data,ok:=s.buildMiniAppData(p.miniAppContext,date)
 if !ok{fail(w,400,"Bad Request: virtual user not found");return}
 send(w,200,map[string]any{"url":p.URL,"init_data":data,"platform":platform,"color_scheme":scheme,"theme_params":miniAppTheme(scheme),"viewport_height":height,"viewport_width":width},"")
}
