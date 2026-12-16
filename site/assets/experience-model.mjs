// Marketing demonstration only; not a Bot API emulator or wire contract.
export function simulate(scenario, allowReply=false) {
  const event=(kind,label,detail,stage)=>({kind,label,detail,stage});
  if(scenario==='callback') return {
    input:'View my order',reply:'Example order #1042 is ready.',outcome:'matched',
    summary:'Expected example reply matched.',
    events:[event('input','Callback selected','order.details',1),event('route','Fixture resolved','order-ready',2),event('reply','Example response','Order #1042 · Ready',3),event('assert','Expected outcome','Matched fixture',4)]
  };
  if(scenario==='permission') return {
    input:'Reply to a selected chat',reply:allowReply?'Example reply accepted.':'Example reply blocked by fixture.',outcome:allowReply?'matched':'blocked',
    summary:allowReply?'Allowed reply matched the fixture.':'Denied reply matched the restricted fixture.',
    events:[event('input','Reply requested','synthetic business chat',1),event('route','Permission evaluated',allowReply?'Reply allowed':'Reply restricted',2),event(allowReply?'reply':'fault',allowReply?'Example response':'Action blocked',allowReply?'Reply accepted':'Denied by fixture',3),event('assert','Expected outcome',allowReply?'Allowed as expected':'Blocked as expected',4)]
  };
  if(scenario==='retry') return {
    input:'Deliver an example update',reply:'Example delivery recovered on retry.',outcome:'matched',
    summary:'Expected recovery matched the fixture.',
    events:[event('input','Delivery requested','synthetic update',1),event('fault','Transient fault','Simulated delivery failure',2),event('retry','Retry fixture','Example delivery recovered',3),event('assert','Expected outcome','Matched recovery fixture',4)]
  };
  throw new RangeError('Unknown demonstration scenario');
}
