const assert=require('node:assert/strict'), fs=require('node:fs'), vm=require('node:vm'), path=require('node:path');
const webDir=path.join(__dirname,'../internal/httpapi/web');
const src=fs.readFileSync(path.join(webDir,'app.js'),'utf8');
const html=fs.readFileSync(path.join(webDir,'index.html'),'utf8');
class FakeElement {
 constructor(tag='div', text=''){this.tagName=tag;this.textContent=text;this.children=[];this.style={};this.events={};this.value='';this.hidden=false;this.disabled=false;this.dataset={};this.attributes={};this.className='';this.classList={toggle:()=>{},add:()=>{},remove:()=>{}}}
 append(...nodes){this.children.push(...nodes)}
 replaceChildren(...nodes){let old=this.value;this.children=nodes;if(this.tagName==='select'){this.value=nodes.some(n=>n.value===old)?old:(nodes[0]?.value??'')}}
 get options(){return this.children} get lastElementChild(){return this.children.at(-1)}
 addEventListener(event,fn){this.events[event]=fn}
 setAttribute(k,v){this.attributes[k]=v}
 removeAttribute(k){delete this.attributes[k]}
 querySelector(s){return s==='.dialog-error'?this.error:this.submit}
 showModal(){this.open=true}
 close(){this.open=false}
 reset(){if(this.elements) for(const x of Object.values(this.elements)) x.value=''}
}
const ids=Object.fromEntries([...html.matchAll(/<([\w-]+)[^>]*?\bid="([^"]+)"/g)].map(m=>[m[2],new FakeElement(m[1])]));
for(const name of ['schedule-resource','booking-resource','resource-type'])ids[name].children=[Object.assign(new FakeElement('option'),{value:''})];
ids.connection.append(new FakeElement('span'),new FakeElement('span'));
for(const [name,fields] of [['resource-form',['name','type','description']],['booking-form',['resource_id','user_name','start_time','end_time']]]){
 const form=ids[name];form.elements=Object.fromEntries(fields.map(f=>[f,new FakeElement(f==='type'||f==='resource_id'?'select':'input')]));
 form.error=new FakeElement('div');form.submit=new FakeElement('button');
}
let resources=[{id:1,name:'Room 305',type:'room',description:'30 seats'}], bookings=[];
let calls=[], nextId=2;
const reply=(data,status=200)=>({ok:status<400,status,json:async()=>data});
const fixtureFetch=async(p,o)=>{
 const {method}=o,b=o.body?JSON.parse(o.body):null;calls.push({p,method,b});
 if(method==='GET')return reply(p.includes('resources')?resources:bookings);
 if(p==='/api/resources'&&method==='POST'){resources.push({id:nextId++,...b});return reply(resources.at(-1),201)}
 if(p.startsWith('/api/resources/')&&method==='PUT'){const id=Number(p.split('/').at(-1));resources=resources.map(r=>r.id===id?{id,...b}:r);return reply(b)}
 if(p.startsWith('/api/resources/')&&method==='DELETE'){const id=Number(p.split('/').at(-1));resources=resources.filter(r=>r.id!==id);return reply(null,204)}
 if(p==='/api/bookings'&&method==='POST'){
  if(bookings.some(x=>x.resource_id===b.resource_id&&new Date(x.start_time)<new Date(b.end_time)&&new Date(x.end_time)>new Date(b.start_time)))return reply({error:{message:'conflict'}},409);
  bookings.push({id:nextId++,...b});return reply(bookings.at(-1),201)
 }
 if(p.startsWith('/api/bookings/')&&method==='PUT'){const id=Number(p.split('/').at(-1));bookings=bookings.map(r=>r.id===id?{id,...b}:r);return reply(b)}
 if(p.startsWith('/api/bookings/')&&method==='DELETE'){const id=Number(p.split('/').at(-1));bookings=bookings.filter(r=>r.id!==id);return reply(null,204)}
 throw Error('unexpected fixture route '+p+' '+method)
}
const option=function(label,value){return Object.assign(new FakeElement('option',label),{value})}
const sandbox={document:{getElementById:id=>ids[id],createElement:t=>new FakeElement(t),querySelectorAll:()=>[]},window:{confirm:()=>true},Option:option,fetch:fixtureFetch,Intl,Date,console,setTimeout};
vm.createContext(sandbox);vm.runInContext(src,sandbox);
const run=code=>vm.runInContext(code,sandbox);
const flush=()=>new Promise(r=>setTimeout(r,10));
async function submit(form){form.events.submit({preventDefault(){},currentTarget:form});await flush();}
(async()=>{
 await flush();
 assert.equal(ids['stat-resources'].textContent,1);
 run('openResource()');ids['resource-form'].elements.name.value='New';ids['resource-form'].elements.type.value='equipment';await submit(ids['resource-form']);
 assert.equal(resources.length,2);assert.equal(ids['stat-resources'].textContent,2);assert.equal(ids['resource-dialog'].open,false);
 run('openResource(state.resources.find(x=>x.name==="New"))');ids['resource-form'].elements.name.value='Edited';await submit(ids['resource-form']);assert.equal(resources[1].name,'Edited');
 run('openBooking(null, 2)');ids['booking-form'].elements.user_name.value='Student';await submit(ids['booking-form']);
 assert.equal(bookings.length,1);assert.equal(ids['stat-bookings'].textContent,1);
 assert.match(bookings[0].start_time,/Z$/);
 run('openBooking(null, 2)');ids['booking-form'].elements.user_name.value='Second';await submit(ids['booking-form']);
 assert.equal(bookings.length,1);assert.match(ids['booking-form'].error.textContent,/409 Conflict/);assert.equal(ids['booking-dialog'].open,true);
 ids['booking-dialog'].close();
 run('openBooking(state.bookings[0])');ids['booking-form'].elements.user_name.value='Updated';await submit(ids['booking-form']);assert.equal(bookings[0].user_name,'Updated');
 assert.equal(run('dayBookings($("schedule-date").value).length'),1);
 await run('removeBooking(state.bookings[0])');assert.equal(bookings.length,0);
 await run('removeResource(state.resources.find(x=>x.id===2))');assert.equal(resources.length,1);
 assert.equal(ids['stat-bookings'].textContent,0);
 assert.ok(calls.some(c=>c.method==='PUT'&&c.p.startsWith('/api/bookings/')));
 assert.ok(calls.some(c=>c.method==='DELETE'&&c.p.startsWith('/api/resources/')));
 console.log('PASS: mocked DOM + API: initial load, resource CRUD, booking CRUD, UTC serialization, 409 handling, day filtering, stats.');
})().catch(e=>{console.error(e);process.exitCode=1})
