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
