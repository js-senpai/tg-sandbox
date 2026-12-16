package runtime

import "testing"

func TestGetMeFullInfoCapabilities(t *testing.T){
 h:=New("123456:local_test",controlKey).(*server)
 verify:=func(token string,privacy,eligible bool){
  t.Helper()
  code,res:=call(t,h,"POST","/bot"+token+"/getMe","{}","")
  if code!=200{t.Fatal(code,res)}
  data:=res["result"].(map[string]any)
  for name,want:=range map[string]bool{
   "is_bot":true,"can_join_groups":true,"can_read_all_group_messages":!privacy,
   "can_connect_to_business":eligible,"supports_guest_queries":false,
   "supports_inline_queries":false,"needs_inline_query_location":false,
   "has_main_web_app":false,"has_topics_enabled":false,
   "allows_users_to_create_topics":false,"has_topic_sidebar":false,
   "can_manage_bots":false,"supports_join_request_queries":false,
  }{if data[name]!=want{t.Errorf("%s: got %v, want %v",name,data[name],want)}}
 }
 verify("123456:local_test",false,false)
 _,token:=addBot(t,h,"Child","full_info_child_bot")
 verify(token,false,false)
 if code,_:=call(t,h,"POST","/sandbox/v1/groups/privacy",`{"enabled":true}`,controlKey);code!=200{t.Fatal(code)}
 verify("123456:local_test",true,false)
 verify(token,false,false)
 _,res:=call(t,h,"GET","/sandbox/v1/bots","",controlKey)
 for _,bot:=range res["result"].([]any){
  if _,ok:=bot.(map[string]any)["can_join_groups"];ok{t.Fatal("getMe capabilities leaked into User profile")}
 }
}
