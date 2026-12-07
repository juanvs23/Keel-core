// A fake model endpoint for the harness bench: it records every request body
// and answers with a short reply, so a real harness CLI can run with no account
// and the bench can read exactly which instructions it sent.
// Usage: MOCK_LOG=/path node mock.js   (listens on 127.0.0.1:9999)
// A fake model endpoint: records every request body, answers with a short streamed reply.
const http = require("http"), fs = require("fs");
const log = process.env.MOCK_LOG || "/tmp/mock.log";
http.createServer((req, res) => {
  let body = "";
  req.on("data", d => body += d);
  req.on("end", () => {
    fs.appendFileSync(log, JSON.stringify({ url: req.url, method: req.method, body }) + "\n");
    // Gemini API, for the Antigravity CLI (it calls :streamGenerateContent?alt=sse).
    if (/:(stream)?[gG]enerateContent/.test(req.url)) {
      const chunk = {candidates:[{content:{role:"model",parts:[{text:"ok"}]},finishReason:"STOP",index:0}],usageMetadata:{promptTokenCount:1,candidatesTokenCount:1,totalTokenCount:2},modelVersion:"m"};
      if (req.url.includes("alt=sse")) { res.writeHead(200, {"content-type":"text/event-stream"}); return res.end(`data: ${JSON.stringify(chunk)}\n\n`); }
      res.setHeader("content-type","application/json"); return res.end(JSON.stringify(chunk));
    }
    // OpenAI Responses API, for Codex.
    if (req.url.startsWith("/v1/responses")) {
      const item = (st, text) => ({type:"message",id:"msg_1",role:"assistant",status:st,content:text?[{type:"output_text",text,annotations:[]}]:[]});
      const resp = (st, out) => ({id:"resp_1",object:"response",created_at:1,status:st,model:"m",output:out,usage:{input_tokens:1,input_tokens_details:{cached_tokens:0},output_tokens:1,output_tokens_details:{reasoning_tokens:0},total_tokens:2}});
      let wantStream = true; try { wantStream = JSON.parse(body).stream !== false; } catch {}
      if (!wantStream) { res.setHeader("content-type","application/json"); return res.end(JSON.stringify(resp("completed",[item("completed","ok")]))); }
      res.writeHead(200, {"content-type":"text/event-stream"});
      const ev = (t, d) => res.write(`event: ${t}\ndata: ${JSON.stringify({type:t,...d})}\n\n`);
      ev("response.created", {response: resp("in_progress", [])});
      ev("response.output_item.added", {output_index:0, item:item("in_progress","")});
      ev("response.content_part.added", {item_id:"msg_1", output_index:0, content_index:0, part:{type:"output_text",text:"",annotations:[]}});
      ev("response.output_text.delta", {item_id:"msg_1", output_index:0, content_index:0, delta:"ok"});
      ev("response.output_text.done", {item_id:"msg_1", output_index:0, content_index:0, text:"ok"});
      ev("response.content_part.done", {item_id:"msg_1", output_index:0, content_index:0, part:{type:"output_text",text:"ok",annotations:[]}});
      ev("response.output_item.done", {output_index:0, item:item("completed","ok")});
      ev("response.completed", {response: resp("completed", [item("completed","ok")])});
      return res.end();
    }
    // Anthropic Messages API, for Claude Code.
    if (req.url.startsWith("/v1/messages/count_tokens")) { res.setHeader("content-type","application/json"); return res.end(JSON.stringify({input_tokens:1})); }
    if (req.url.startsWith("/v1/messages")) {
      let wantStream = false; try { wantStream = JSON.parse(body).stream === true; } catch {}
      const msg = {id:"msg_1",type:"message",role:"assistant",model:"m",content:[],stop_reason:null,stop_sequence:null,usage:{input_tokens:1,output_tokens:1}};
      if (!wantStream) { res.setHeader("content-type","application/json"); return res.end(JSON.stringify({...msg,content:[{type:"text",text:"ok"}],stop_reason:"end_turn"})); }
      res.writeHead(200, {"content-type":"text/event-stream"});
      const ev = (t, d) => res.write(`event: ${t}\ndata: ${JSON.stringify({type:t,...d})}\n\n`);
      ev("message_start", {message: msg});
      ev("content_block_start", {index:0, content_block:{type:"text",text:""}});
      ev("content_block_delta", {index:0, delta:{type:"text_delta",text:"ok"}});
      ev("content_block_stop", {index:0});
      ev("message_delta", {delta:{stop_reason:"end_turn",stop_sequence:null}, usage:{output_tokens:1}});
      ev("message_stop", {});
      return res.end();
    }
    if (req.url.includes("/models")) { res.setHeader("content-type","application/json"); return res.end(JSON.stringify({data:[{id:"m",object:"model"}]})); }
    let stream = true; try { stream = JSON.parse(body).stream !== false; } catch {}
    if (stream) {
      res.writeHead(200, {"content-type":"text/event-stream"});
      const chunk = (delta, fin) => `data: ${JSON.stringify({id:"1",object:"chat.completion.chunk",created:1,model:"m",choices:[{index:0,delta,finish_reason:fin||null}]})}\n\n`;
      res.write(chunk({role:"assistant",content:""})); res.write(chunk({content:"ok"})); res.write(chunk({}, "stop"));
      res.end("data: [DONE]\n\n");
    } else {
      res.setHeader("content-type","application/json");
      res.end(JSON.stringify({id:"1",object:"chat.completion",created:1,model:"m",choices:[{index:0,message:{role:"assistant",content:"ok"},finish_reason:"stop"}],usage:{prompt_tokens:1,completion_tokens:1,total_tokens:2}}));
    }
  });
}).listen(9999, "127.0.0.1");
