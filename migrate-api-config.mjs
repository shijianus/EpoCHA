import {readFile,open,rename} from 'node:fs/promises';
import {createHmac} from 'node:crypto';

const path=process.argv[2];if(!path)throw Error('configuration path required');
const cfg=JSON.parse(await readFile(path,'utf8'));
if(cfg.sites.some(s=>Object.hasOwn(s,'secret'))){
  const master=Buffer.from(cfg.master,'base64url');
  const digest=(purpose,value)=>createHmac('sha256',createHmac('sha256',master).update('epocha-api-v1/'+purpose).digest()).update(value).digest();
  for(const site of cfg.sites){if(Object.hasOwn(site,'secret')){const secret=site.site_key===cfg.demo_site?digest('demo-client',cfg.demo_site).toString('base64url'):site.secret;site.secret_digest=digest('secret',secret).toString('base64url');delete site.secret;}}
  const handle=await open(path+'.digest-next','wx',0o600);try{await handle.writeFile(JSON.stringify(cfg,null,2));await handle.sync()}finally{await handle.close()}
  await rename(path+'.digest-next',path);
  process.stdout.write('Configuration now stores site digests; no secret values printed.\n');
}
