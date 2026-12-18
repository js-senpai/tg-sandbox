#!/usr/bin/env node
'use strict';
// Local stdio MCP adapter for the versioned sandbox control API.
const http = require('node:http');
const tools = require('./mcp-tools.json');
const readOnly = new Set(['health','bots_list','messages_list','scenario_validate','snapshot_list','fault_list']);
const scoped = new Set(['messages_list','message_send','scenario_validate','scenario_run','fault_list','fault_set','fault_clear']);
const own = (object, key) => Object.prototype.hasOwnProperty.call(object, key);
const object = value => value !== null && typeof value === 'object' && !Array.isArray(value);

// JSON.parse alone accepts duplicate keys. Parse containers here and delegate
// primitive syntax and string escapes to JSON.parse.
function parse(text) {
  let i = 0;
  const space = () => { while (/[\x20\t\r\n]/.test(text[i] || '\0')) i++; };
  function string() {
    const start = i++;
    while (i < text.length) {
      const ch = text[i++];
      if (ch === '\\') i++;
      else if (ch === '"') return JSON.parse(text.slice(start, i));
    }
    throw Error('invalid JSON');
  }
  function value(depth) {
    if (depth > 32) throw Error('invalid JSON');
    space();
    if (text[i] === '"') return string();
    if (text[i] === '{' || text[i] === '[') {
      const isObject = text[i++] === '{', end = isObject ? '}' : ']';
      const result = isObject ? Object.create(null) : [];
      space();
      if (text[i] === end) { i++; return result; }
      for (;;) {
        space();
        if (isObject) {
          if (text[i] !== '"') throw Error('invalid JSON');
          const key = string();
          if (own(result, key)) throw Error('invalid JSON');
          space();
          if (text[i++] !== ':') throw Error('invalid JSON');
          result[key] = value(depth + 1);
        } else result.push(value(depth + 1));
        space();
        if (text[i] === end) { i++; return result; }
        if (text[i++] !== ',') throw Error('invalid JSON');
      }
    }
    const match = /^(?:true|false|null|-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?)/.exec(text.slice(i));
    if (!match) throw Error('invalid JSON');
    i += match[0].length;
    const result = JSON.parse(match[0]);
    if (typeof result === 'number' && !Number.isFinite(result)) throw Error('invalid JSON');
    return result;
  }
  const result = value(0);
  space();
  if (i !== text.length) throw Error('invalid JSON');
  return result;
}

function client(root, key, readOnlyMode) {
  const match = /^http:\/\/127\.0\.0\.1:([1-9][0-9]{0,4})$/.exec(root);
  if (!match || Number(match[1]) > 65535 || !/^[!-~]{1,256}$/.test(key)) throw Error('invalid local configuration');
  function request(path, body) {
    const data = body === undefined ? undefined : Buffer.from(JSON.stringify(body));
    if (data && data.length > 65536) return Promise.reject(Error('scenario or arguments too large'));
    return new Promise((resolve, reject) => {
      const headers = path === '/health' ? {} : {Authorization: 'Bearer ' + key};
      if (data) { headers['Content-Type'] = 'application/json'; headers['Content-Length'] = data.length; }
      const req = http.request(root + path, {method: data ? 'POST' : 'GET', headers, agent: false}, res => {
        if (res.statusCode !== 200) {
          res.resume();
          reject(Error('sandbox request failed (HTTP ' + res.statusCode + ')'));
          return;
        }
        const chunks = [];
        let size = 0;
        res.on('data', chunk => {
          size += chunk.length;
          if (size > (256 << 10)) { res.destroy(); reject(Error('sandbox response unavailable or too large')); }
          else chunks.push(chunk);
        });
        res.on('error', () => reject(Error('local sandbox transport failed')));
        res.on('end', () => {
          try {
            const envelope = parse(Buffer.concat(chunks).toString('utf8'));
            if (envelope.ok !== true || !own(envelope, 'result')) throw Error();
            resolve(envelope.result);
          } catch { reject(Error('invalid sandbox response')); }
        });
      });
      req.setTimeout(20000, () => req.destroy());
      req.on('error', () => reject(Error('local sandbox transport failed')));
      req.end(data);
    });
  }
  async function invoke(name, args) {
    const invalid = () => { throw Error('invalid tool arguments'); };
    if (!object(args)) invalid();
    args = {...args};
    let base = '/sandbox/v1/';
    const integer = (v, low = 1) => Number.isSafeInteger(v) && v >= low;
    const fields = (allowed, required = []) => {
      if (Object.keys(args).some(k => !allowed.includes(k)) || required.some(k => !own(args,k))) invalid();
    };
    if (own(args,'bot_id')) {
      const id = args.bot_id;
      if (!scoped.has(name) || !integer(id)) invalid();
      delete args.bot_id;
      base += 'bots/' + id + '/';
    }
    switch (name) {
      case 'health': fields([]); return request('/health');
      case 'bots_list': {
        fields([]);
        const result = await request(base + 'bots');
        if (!Array.isArray(result)) throw Error('invalid bot profile response');
        return result.map(profile);
      }
      case 'bot_create': {
        fields(['first_name','username'], ['first_name','username']);
        const result = await request(base + 'bots', args);
        return profile(result.bot);
      }
      case 'snapshot_list': case 'fault_list': case 'fault_clear':
        fields([]);
        return request(base + (name === 'snapshot_list' ? 'snapshots' : 'faults'), name === 'fault_clear' ? {clear:true} : undefined);
      case 'messages_list': {
        fields(['chat_id']);
        let query = '';
        if (own(args,'chat_id')) {
          if (!integer(args.chat_id, -Number.MAX_SAFE_INTEGER) || args.chat_id === 0) invalid();
          query = '?chat_id=' + args.chat_id;
        }
        return request(base + 'messages' + query);
      }
      case 'message_send':
        fields(['user_id','text'], ['user_id','text']);
        if (!integer(args.user_id) || typeof args.text !== 'string' || !args.text) invalid();
        return request(base + 'messages', args);
      case 'scenario_validate': case 'scenario_run':
        fields(['version','steps'], ['version','steps']);
        return request(base + 'scenarios/' + name.split('_')[1], args);
      case 'snapshot_create': case 'snapshot_restore': case 'snapshot_delete':
        fields(['name'], ['name']);
        if (typeof args.name !== 'string' || !args.name) invalid();
        return request(base + 'snapshots', {...args, action:name.split('_')[1]});
      case 'fault_set':
        fields(['method','kind','count','status','delay_ms','retry_after']);
        return request(base + 'faults', args);
      default: throw Error('unknown tool');
    }
  }
  return {request, invoke, tools:tools.filter(t => !readOnlyMode || readOnly.has(t.name))};
}
function profile(bot) {
  if (!object(bot) || !Number.isSafeInteger(bot.id) || bot.id < 1) throw Error('invalid bot profile response');
  return Object.fromEntries(['id','is_bot','first_name','username'].filter(k => own(bot,k)).map(k => [k,bot[k]]));
}
async function serve(c) {
  let initialized = false, ready = false;
  const known = new Set(c.tools.map(t => t.name));
  const error = (id, code, message) => ({jsonrpc:'2.0', id, error:{code,message}});
  const result = (id, value) => ({jsonrpc:'2.0', id, result:value});
  const validParams = (p, keys) => object(p) && Object.keys(p).every(k => keys.includes(k) || k === '_meta') && (!own(p,'_meta') || object(p._meta));
  async function handle(line) {
    let frame;
    try { frame = parse(line); } catch { return error(null,-32700,'Parse error'); }
    if (!object(frame) || Object.keys(frame).some(k => !['jsonrpc','id','method','params'].includes(k)) ||
        frame.jsonrpc !== '2.0' || typeof frame.method !== 'string' || !frame.method ||
        (own(frame,'id') && !['string','number'].includes(typeof frame.id))) return error(null,-32600,'Invalid Request');
    const {id, method} = frame, p = own(frame,'params') ? frame.params : {};
    if (!own(frame,'id')) {
      if (method === 'notifications/initialized' && initialized && validParams(p,[])) ready = true;
      return null;
    }
    if (method === 'initialize') {
      const valid = validParams(p,['protocolVersion','capabilities','clientInfo']) && typeof p.protocolVersion === 'string' &&
        !!p.protocolVersion && object(p.capabilities) && object(p.clientInfo) &&
        typeof p.clientInfo.name === 'string' && !!p.clientInfo.name && typeof p.clientInfo.version === 'string' && !!p.clientInfo.version;
      if (initialized || !valid) return error(id,-32602,'Invalid initialization');
      initialized = true;
      return result(id,{protocolVersion:'2025-06-18',capabilities:{tools:{}},serverInfo:{name:'tg-sandbox',version:'0.0.0-alpha.0'}});
    }
    if (method === 'ping') return validParams(p,[]) ? result(id,{}) : error(id,-32602,'Invalid params');
    if (!ready) return error(id,-32002,'Server not initialized');
    if (method === 'tools/list') return validParams(p,[]) ? result(id,{tools:c.tools}) : error(id,-32602,'Invalid params');
    if (method === 'tools/call') {
      if (!validParams(p,['name','arguments']) || !known.has(p.name)) return error(id,-32602,'Invalid tool name');
      let value, failed = false;
      try { value = JSON.stringify(await c.invoke(p.name, own(p,'arguments') ? p.arguments : {})); }
      catch (e) { value = e.message; failed = true; }
      return result(id,{content:[{type:'text',text:value}],isError:failed});
    }
    return error(id,-32601,'Method not found');
  }
  let buffer = Buffer.alloc(0);
  for await (const chunk of process.stdin) {
    buffer = Buffer.concat([buffer, chunk]);
    let end;
    while ((end = buffer.indexOf(10)) !== -1) {
      if (end > (128 << 10)) throw Error('frame too large');
      const line = buffer.subarray(0,end).toString('utf8');
      buffer = buffer.subarray(end + 1);
      const response = await handle(line);
      if (response) process.stdout.write(JSON.stringify(response) + '\n');
    }
    if (buffer.length > (128 << 10)) throw Error('frame too large');
  }
  if (buffer.length) {
    const response = await handle(buffer.toString('utf8'));
    if (response) process.stdout.write(JSON.stringify(response) + '\n');
  }
}
if (require.main === module) {
  const mode = process.env.TG_SANDBOX_MCP_READ_ONLY || '';
  Promise.resolve().then(() => {
    if (!['','0','1'].includes(mode)) throw Error();
    return serve(client(process.env.TG_SANDBOX_API_ROOT || '', process.env.TG_SANDBOX_CONTROL_KEY || '', mode === '1'));
  }).catch(() => { process.stderr.write('TG Sandbox MCP: invalid configuration or transport failure\n'); process.exitCode = 1; });
}
module.exports = {client, parse};
