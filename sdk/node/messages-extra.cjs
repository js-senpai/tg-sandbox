'use strict';

const actions = new Set(['typing', 'upload_photo', 'record_video', 'upload_video', 'record_voice',
 'upload_voice', 'upload_document', 'choose_sticker', 'find_location', 'record_video_note', 'upload_video_note']);

function create(ctx) {
 const {clone, bad, fail, number, only, account, message, bot, userChat, groupSend, groupHistory} = ctx;
 function destination(p, id, text) {
  if (id < 0) return groupSend(p, id, text);
  const a = account(p, id);
  if (!a.started || a.blocked) fail(403, 'Forbidden: bot cannot send to this user');
  return message(p, bot(p), userChat(a.user), text);
 }
 function stored(p, m) {
  if (m.chat.id < 0) return groupHistory(m.chat.id).flatMap(s => s.messages.filter(x => x.chat.id === m.chat.id && x.message_id === m.message_id));
  return [m];
 }
 function source(p, chat, id) {
  const m = p.messages.find(x => x.chat.id === chat && x.message_id === id);
  if (!m) bad('message not found');
  return m;
 }
 function send(p, method, q) {
  if (method === 'forwardMessages' || method === 'copyMessages') {
   if (!only(q, ['chat_id','from_chat_id','message_ids'])) bad('unsupported forwarding parameter');
   let ids = q.message_ids;
   if (typeof ids === 'string') { try { ids = JSON.parse(ids); } catch { bad('invalid message IDs'); } }
   if (!Array.isArray(ids) || !ids.length || ids.length > 100 ||
       ids.some((id, index) => !Number.isSafeInteger(id) || id < 1 || index > 0 && id <= ids[index-1])) bad('invalid message IDs');
   const result = [];
   for (const id of ids) {
    const original = p.messages.find(m => m.chat.id === number(q.from_chat_id) && m.message_id === id);
    if (!original || original.has_protected_content || original.successful_payment || original.invoice || original.web_app_data) continue;
    const sent = send(p, method === 'forwardMessages' ? 'forwardMessage' : 'copyMessage',
     {chat_id:q.chat_id, from_chat_id:q.from_chat_id, message_id:id});
    result.push({message_id:sent.message_id});
   }
   return result;
  }
  if (method === 'sendChatAction') {
   if (!only(q, ['chat_id', 'action']) || !actions.has(q.action)) bad('invalid chat action');
   const id = number(q.chat_id);
   if (id < 0) {
    const g = p.groups[id], member = g?.members[p.bot.id];
    if (!g || g.chat.type === 'channel' || !member || !['creator','administrator','member','restricted'].includes(member.status) || !member.can_send_messages) bad('chat action not permitted');
   } else {
    const a = account(p, id);
    if (!a.started || a.blocked) fail(403, 'Forbidden: bot cannot send to this user');
   }
   return true;
  }
  const id = number(q.chat_id);
  if (!Number.isSafeInteger(id) || !id) bad('invalid chat');
  let content, original;
  if (method === 'sendLocation') {
   if (!only(q, ['chat_id','latitude','longitude','horizontal_accuracy'])) bad('unsupported location parameter');
   const {latitude, longitude, horizontal_accuracy} = q;
   const numeric = x => (typeof x === 'number' || typeof x === 'string' && x.trim() !== '') && Number.isFinite(Number(x));
   if (!numeric(latitude) || !numeric(longitude) || Math.abs(Number(latitude)) > 90 || Math.abs(Number(longitude)) > 180 ||
       horizontal_accuracy !== undefined && (!numeric(horizontal_accuracy) || Number(horizontal_accuracy) < 0 || Number(horizontal_accuracy) > 1500)) bad('invalid location');
   content = {location: {latitude: Number(latitude), longitude: Number(longitude),
    ...(horizontal_accuracy === undefined ? {} : {horizontal_accuracy: Number(horizontal_accuracy)})}};
  } else if (method === 'sendVenue') {
   const optional = ['foursquare_id','foursquare_type','google_place_id','google_place_type'];
   if (!only(q, ['chat_id','latitude','longitude','title','address',...optional]) ||
       !['title','address'].every(k => typeof q[k] === 'string' && q[k].length) ||
       optional.some(k => q[k] !== undefined && typeof q[k] !== 'string')) bad('invalid venue');
   const lat = Number(q.latitude), lon = Number(q.longitude);
   if (q.latitude === undefined || q.longitude === undefined || q.latitude === '' || q.longitude === '' ||
       !Number.isFinite(lat) || !Number.isFinite(lon) || Math.abs(lat) > 90 || Math.abs(lon) > 180) bad('invalid venue');
   content = {venue: {location:{latitude:lat,longitude:lon},title:q.title,address:q.address,
    ...Object.fromEntries(optional.filter(k => q[k] !== undefined).map(k => [k,q[k]]))}};
  } else if (method === 'sendContact') {
   if (!only(q, ['chat_id','phone_number','first_name','last_name','vcard'])) bad('unsupported contact parameter');
   if (typeof q.phone_number !== 'string' || !q.phone_number || typeof q.first_name !== 'string' || !q.first_name ||
       q.last_name !== undefined && typeof q.last_name !== 'string' || q.vcard !== undefined && (typeof q.vcard !== 'string' || Buffer.byteLength(q.vcard) > 2048)) bad('invalid contact');
   content = {contact: Object.fromEntries(['phone_number','first_name','last_name','vcard'].filter(k => q[k] !== undefined).map(k => [k,q[k]]))};
  } else {
   if (!only(q, ['chat_id','from_chat_id','message_id'])) bad('unsupported forwarding parameter');
   original = source(p, number(q.from_chat_id), number(q.message_id));
   if (original.has_protected_content || original.successful_payment || original.invoice || original.web_app_data) bad('message cannot be copied or forwarded');
   content = clone(original);
   for (const key of ['message_id','from','chat','date','edit_date','reply_to_message','reply_markup','sender_chat','sender_business_bot','business_connection_id','media_group_id']) delete content[key];
   if (method === 'forwardMessage') {
    const origin = original.forward_origin ?? (original.sender_chat
     ? {type: original.chat.type === 'channel' ? 'channel' : 'chat', date: original.date, [original.chat.type === 'channel' ? 'chat' : 'sender_chat']: clone(original.sender_chat)}
     : {type:'user', date:original.date, sender_user:clone(original.from)});
    if (origin.type === 'channel' && !origin.message_id) origin.message_id = original.message_id;
    content.forward_origin = origin;
   } else delete content.forward_origin;
  }
  const m = destination(p, id, '');
  for (const target of stored(p, m)) {
   delete target.text;
   delete target.entities;
   Object.assign(target, clone(content));
  }
  const result = stored(p, m)[0];
  return method === 'copyMessage' ? {message_id: result.message_id} : clone(result);
 }
 return {send};
}
module.exports = {create};
