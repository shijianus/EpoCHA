"use strict";
(async()=>{try{const r=await fetch('/research/ocr-summary.json');if(!r.ok)throw Error();const data=await r.json();document.querySelector('#status').textContent=`独立留出集 ${data.samples} 题 · ${data.ocrCalls} 次隔离OCR调用 · 真人 NOT_RUN`;
const table=document.createElement('table'),head=table.createTHead().insertRow();for(const text of ['配置 / 模式','整串精确','95%区间','字符错误率','大小写错误','工具失败 / 畸形']){const c=document.createElement('th');c.textContent=text;head.append(c)}
const body=document.createElement('tbody');table.append(body);
for(const [configuration,{groups}]of Object.entries(data.configurations))for(const[mode,g]of Object.entries(groups)){const row=body.insertRow();for(const text of [configuration+' / '+mode,`${g.exact}/${g.n} (${(g.exact_rate*100).toFixed(1)}%)`,g.exact_95ci.map(n=>(n*100).toFixed(1)+'%').join('–'),(g.character_error_rate*100).toFixed(1)+'%',g.case_errors,`${g.tool_failures} / ${g.malformed}`])row.insertCell().textContent=text}
document.querySelector('#metrics').append(table)
}catch{document.querySelector('#status').textContent='评估结果尚不可用。请查看交付记录，不将缺失结果视为通过。'}})();
