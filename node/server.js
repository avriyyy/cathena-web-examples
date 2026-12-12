const http=require('http');const port=process.env.PORT||3000;
http.createServer((req,res)=>{res.setHeader('content-type','text/html; charset=utf-8');res.end(`<h1>Node Cathena berhasil</h1><p>Env: ${process.env.CATHENA_EXAMPLE||'-'}</p>`)}).listen(port,'0.0.0.0');
