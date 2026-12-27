// install.go fills in the action numbers and the icons, then puts this script into page.html.
const NUM=/*ACTIONS*/{}, ICON=/*ICONS*/{};
const $=id=>document.getElementById(id), app=$('app');
let s={c:false,why:'Waiting for sc-phonebox'}, seen=0, tab='flight', auto=true, lastAuto='', ackAt=0, scAt=0, strip='';
const el=(t,c,x)=>{const e=document.createElement(t);if(c)e.className=c;if(x!=null)e.textContent=x;return e};
// States: true/false, 'mid' (moving), null (not on this ship), or [state, text]
const S=()=>s.ship||{}, set=k=>()=>S().set&&k in S().set?S().set[k]:null, pw=k=>()=>S().pw?S().pw[k]:null;
const dep=k=>()=>{const v=S()[k];return !v?null:v==='deployed'?[true,'Deployed']:v==='retracted'?[false,'Retracted']:['mid',v==='deploying'?'Deploying…':'Retracting…']};
const op=k=>()=>s.op?s.op===k:null;
const QT={off:'Off',idle:'Ready',aligning:'Aligning',traveling:'Traveling',cooldown:'Cooldown'};
const quantum=()=>{const q=S().q;if(!q)return null;return [q.st==='traveling'?true:q.st==='aligning'||q.st==='cooldown'?'mid':false,q.st==='idle'&&q.spool<1?'Spool '+pct(q.spool):QT[q.st]||'']};
const master=()=>{const m=S().mode;return !m?null:[S().spooled?m==='navigation':'mid',m==='navigation'?'NAV':m==='scm'?'SCM':'Stealth']};
const onoff=(f,a,b)=>()=>{const v=f();return v==null?null:[v,v?a:b]};
const PAGES={
flight:['Flight',[
 ['v_flightready','Flight ready','rocket'],['v_power_toggle','Power','power',pw('main')],['v_toggle_landing_system','Landing gear','plane-landing',dep('gear')],
 ['v_vtol_toggle','VTOL','arrow-up-from-line',dep('vtol')],['v_lights','Lights','lightbulb',()=>s.ship?S().lights:null],['v_atc_request','ATC','radio-tower'],
 ['v_master_mode_cycle','SCM / NAV','refresh-cw',master],['v_set_quantum_mode','Quantum mode','atom',op('quantum_navigation')],['v_toggle_qdrive_engagement','Quantum drive','zap',quantum],
 ['v_starmap','Star map','map'],['v_ifcs_vector_decoupling_toggle','Coupled','link',set('coupled')],['v_ifcs_speed_limiter_toggle','Speed limiter','gauge',set('limiter')],
 ['v_ifcs_toggle_gforce_safety','G-safe','shield',set('gsafe')],['v_ifcs_toggle_esp','ESP','crosshair',set('esp')],['v_invoke_ping','Radar ping','radar'],
 ['v_toggle_docking_request','Docking','anchor'],['v_target_hail','Hail','phone'],['v_toggle_all_doors','Doors','door-open',onoff(()=>S().doors,'Open','Closed')]]],
ship:['Ship',[
 ['v_power_toggle','Power','power',pw('main')],['v_power_toggle_thrusters','Thrusters','rocket',pw('engines')],['v_power_toggle_shields','Shields','shield',pw('shields')],
 ['v_power_toggle_weapons','Weapons','crosshair',pw('weapons')],['v_toggle_all_doors','Doors','door-open',onoff(()=>S().doors,'Open','Closed')],['v_toggle_all_doorlocks','Door locks','lock',onoff(()=>S().locked,'Locked','Unlocked')],
 ['v_toggle_all_portlocks','Port locks','lock-open'],['v_transform_cycle','Wings','split',dep('wings')],['v_light_amplification_toggle','Night vision','moon',set('night')],
 ['v_flight_advanced_hud_toggle','Advanced HUD','eye'],['v_ifcs_gravity_compensation_toggle','Gravity comp.','magnet',set('grav')],['v_ifcs_wind_compensation_toggle','Wind comp.','wind',set('wind')],
 ['v_ifcs_proximity_assist_toggle','Proximity','locate',set('prox')],['v_ifcs_stability_toggle','Stability','compass',set('stab')],['v_weapon_gimbals_state_toggle','Gimbals','focus',onoff(()=>s.ship?s.gimbals:null,'Locked','Free')],
 ['v_atc_loading_area_request','Loading area','layers'],['v_eject','Eject','armchair',null,1],['v_self_destruct','Self-destruct','skull',null,1]]],
foot:['On foot',[
 ['mobiglas','mobiGlas','smartphone'],['v_starmap','Star map','map'],['pc_pit_inventory','Inventory','backpack'],['toggleEquipHelmet','Helmet','hard-hat'],['toggle_flashlight','Flashlight','flashlight'],['visor_wipe','Wipe visor','droplets'],
 ['emote_wave','Wave','hand'],['emote_salute','Salute','user'],['emote_point','Point','locate'],['emote_agree','Agree','thumbs-up'],['emote_disagree','Disagree','thumbs-down'],['emote_dance','Dance','music'],
 ['foip_viewownplayer','View self','eye'],['foip_cyclechannel','Voice channel','megaphone'],['headtrack_enabled','Head tracking','rotate-3d'],['headtrack_recenter_device','Recenter head','focus'],['hmd_toggle','VR headset','scan'],['hmd_recenter','Recenter VR','locate']]],
mine:['Mining',[
 ['v_set_mining_mode','Mining mode','pickaxe',op('mining')],['v_toggle_mining_laser_type','Laser type','refresh-cw'],['v_mining_use_permanent_modifier','Fixed module','sparkles'],
 ['v_mining_use_consumable1','Module 1','flame'],['v_mining_use_consumable2','Module 2','flame'],['v_mining_use_consumable3','Module 3','flame'],
 ['v_set_scan_mode','Scan mode','scan',op('scanning')],['v_scanning_trigger_scan','Scan','scan-line'],['v_invoke_ping','Radar ping','radar'],
 ['v_set_flight_mode','Flight mode','plane',op('flight')],['v_lights','Lights','lightbulb',()=>s.ship?S().lights:null],['v_jettison_volatile_cargo','Jettison volatile','bomb',null,1]]],
salv:['Salvage',[
 ['v_set_salvage_mode','Salvage mode','recycle',op('salvage')],['v_salvage_focus_all_heads','All heads','layers'],['v_salvage_focus_left','Left head','chevrons-up'],['v_salvage_focus_right','Right head','chevrons-down'],['v_salvage_focus_fracture','Fracture','split'],['v_salvage_focus_disintegrate','Disintegrate','flame'],
 ['v_salvage_decrease_beam_spacing','Narrow beams','minimize-2'],['v_salvage_increase_beam_spacing','Widen beams','maximize-2'],['v_salvage_toggle_beam_spacing_axis','Beam axis','rotate-3d'],['v_salvage_toggle_gimbal_mode','Gimbal','focus'],['v_salvage_reset_gimbal','Reset gimbal','locate'],['v_salvage_cycle_modifiers_focused','Focused module','refresh-cw'],
 ['v_salvage_cycle_modifiers_left','Left module','sparkles'],['v_salvage_cycle_modifiers_right','Right module','sparkles'],['v_salvage_cycle_modifiers_structural','Struct. module','sparkles'],['tractor_beam_vehicle_decrease_distance','Tractor −','magnet'],['tractor_beam_vehicle_increase_distance','Tractor +','magnet'],['v_set_flight_mode','Flight mode','plane',op('flight')]]],
scan:['Scan',[
 ['v_set_scan_mode','Scan mode','scan',op('scanning')],['v_scanning_trigger_scan','Scan','scan-line'],['v_invoke_ping','Radar ping','radar'],
 ['v_dec_scan_focus_level','Angle −','minimize-2'],['v_inc_scan_focus_level','Angle +','maximize-2'],['v_target_hail','Hail','phone'],
 ['v_set_flight_mode','Flight mode','plane',op('flight')],['v_set_guns_mode','Guns mode','crosshair',op('combat')],['v_set_quantum_mode','Quantum mode','atom',op('quantum_navigation')]]],
emo:['Emotes',[
 ['wave','Wave','hand'],['salute','Salute','user'],['greet','Greet','hand'],['bow','Bow','user'],['agree','Agree','thumbs-up'],['disagree','Disagree','thumbs-down'],['point','Point','locate'],['come','Come','chevrons-down'],
 ['wait','Wait','timer'],['attention','Attention','triangle-alert'],['cheer','Cheer','party-popper'],['clap','Clap','sparkles'],['laugh','Laugh','laugh'],['dance','Dance','music'],['flex','Flex','biceps-flexed'],['flirt','Flirt','heart'],
 ['gloat','Gloat','crown'],['whistle','Whistle','megaphone'],['launch','Launch','rocket'],['chicken','Chicken','bird'],['burp','Burp','beer'],['smell','Smell','wind'],['blah','Blah','megaphone'],['bored','Bored','moon'],
 ['angry','Angry','angry'],['rude','Rude','hand-metal'],['taunt','Taunt','swords'],['threaten','Threaten','skull'],['cry','Cry','frown'],['gasp','Gasp','circle-dot'],['failure','Failure','frown'],['sleep','Sleep','moon'],
 ['sit','Sit','armchair'],['atease','At ease','user']].map(e=>['emote_'+e[0],e[1],e[2]])]};
const pct=v=>Math.round(v*100)+'%', nf=new Intl.NumberFormat('en-US'), num=v=>nf.format(v);
const dist=m=>m==null?'–':Math.abs(m)>=1e9?nf.format(Math.round(m/1e8)/10)+' Gm':Math.abs(m)>=1e6?nf.format(Math.round(m/1e5)/10)+' Mm':Math.abs(m)>=1e4?nf.format(Math.round(m/100)/10)+' km':num(Math.round(m))+' m';
const mmss=t=>Math.floor(t/60)+':'+String(Math.floor(t%60)).padStart(2,'0');
const lvl=(l,v)=>v==null?null:[l,pct(v),v,v<.15?'x':v<.35?'w':''];
function gauges(){
 const h=S(),v=s.vit,q=h.q,out=[];
 if(!s.c||!s.ingame)return [['Status',s.c?'Game menu':s.why||'Game not detected',null,'wide']];
 if(tab==='foot'||tab==='emo'||!s.ship){
  if(v)out.push(lvl('Health',v.hp),lvl('Oxygen',v.o2),lvl('Hunger',v.food),lvl('Thirst',v.drink),['Heart bpm',String(v.bpm)],['Body',v.temp+' °C']);
  out.push(['aUEC',num(s.uec)]);
 }else if(q&&(q.st==='traveling'||q.st==='aligning')){
  out.push([q.st==='traveling'?'Traveling to':'Aligning to',q.dest||'–',q.st==='traveling'?null:q.cal,'wide']);
  if(q.eta)out.push(['Arrival',mmss(q.eta)],['Distance',dist(q.dist)]);
  out.push(['Speed',dist(h.speed)+'/s'],lvl('Quantum',h.qt),lvl('Shields',h.shield));
 }else{
  out.push(['Speed m/s',num(h.speed)],['Altitude',dist(h.alt!=null?h.alt:h.ralt)],['Heading',String(h.hdg).padStart(3,'0')+'°'],h.g!=null?['G-force',h.g.toFixed(1)]:null,
   lvl('Shields',h.shield),lvl('Hull',h.hull),lvl('Hydrogen',h.h2),lvl('Quantum',h.qt),h.boost!=null?lvl(h.boosting?'Boosting':'Boost',h.boost):null);
 }
 const c=s.contract;
 if(c&&(tab==='foot'))out.push([c.total?'Contract '+c.done+'/'+c.total:'Contract',c.goal||c.title,null,'wide']);
 return out.filter(Boolean);
}
function drawStrip(){
 const g=gauges(),sig=JSON.stringify(g);if(sig===strip)return;strip=sig;
 $('strip').replaceChildren(...g.map(([l,v,r,c])=>{const d=el('div','g '+(c||''));d.append(el('b','',v),el('span','',l));if(r!=null){const u=el('u');u.style.width=Math.max(0,Math.min(1,r))*100+'%';d.append(u)}return d}));
}
let keys=[];
function press(k){
 k.b.classList.add('go');setTimeout(()=>k.b.classList.remove('go'),160);
 if(!s.c){flash(k,'err',s.why||'Game not detected');return}
 if(s.demo){flash(k,'ok','Demo');return}
 phonebox.run('sc',NUM[k.a]);
}
function flash(k,c,m){clearTimeout(k.t);k.b.classList.remove('ok','err');k.b.classList.add(c);k.msg=m||'';paint(k);k.t=setTimeout(()=>{k.b.classList.remove(c);k.msg='';paint(k)},c==='err'?1800:500)}
function paint(k){
 let v=k.f?k.f():undefined,t='';if(!s.c||!s.ingame)v=undefined;
 if(Array.isArray(v)){t=v[1];v=v[0]}else if(v===true)t='On';else if(v===false)t='Off';
 if(v===null)t='Not fitted';if(k.w)t='Hold';
 k.b.classList.toggle('on',v===true);k.b.classList.toggle('mid',v==='mid');k.b.classList.toggle('na',v===null);
 k.s.textContent=k.msg||t;k.s.hidden=!k.s.textContent;
}
function build(){
 $('keys').className=tab==='emo'?'many':'';$('keys').scrollTop=0;
 keys=PAGES[tab][1].map(([a,l,i,f,w])=>{
  const b=el('button','k'+(w?' warn':'')),k={a,f,w,b,s:el('small'),msg:''};
  b.innerHTML=ICON[i]||'';b.append(el('em','',l),k.s);
  if(w){let t;b.append(el('p'));const stop=()=>{clearTimeout(t);b.classList.remove('hold')};
   b.onpointerdown=()=>{b.classList.add('hold');t=setTimeout(()=>{stop();press(k)},1200)};b.onpointerup=b.onpointercancel=b.onpointerleave=stop;b.oncontextmenu=e=>e.preventDefault()}
  else b.onclick=()=>press(k);
  return k});
 $('keys').replaceChildren(...keys.map(k=>k.b));
 for(const b of $('tabs').children)b.classList.toggle('on',b.id==='auto'?auto:b.dataset.t===tab);
 strip='';draw();
}
function want(){
 if(!s.c||!s.ingame||!s.role&&!s.move)return '';
 if(s.role!=='pilot')return 'foot';
 return {mining:'mine',salvage:'salv',scanning:'scan'}[s.op]||'flight';
}
function draw(){
 const stale=s.c&&Date.now()-seen>7000,h=s.ship;
 app.className=(s.c?'live':'off')+(s.demo?' demo':'')+(stale?' stale':'')+(s.dead?' dead':'');
 $('ship').textContent=h?h.name:s.c&&s.ingame?(s.move==='eva'?'EVA':'On foot'):'Star Citizen';
 $('place').textContent=stale?'Data frozen':s.dead?'Character dead':!s.c?(s.why||'Game not detected'):(s.demo?'DEMO · ':'')+(s.place||(s.ingame?'':'Game menu'));
 $('arm').hidden=!s.arm;$('crime').hidden=!s.crime;$('crime').textContent='CrimeStat '+s.crime;
 $('lamps').replaceChildren(...Object.keys(h&&h.ann||{}).length?['PWR','WPN','THR','SHLD','COOL','QDRV','RADR','PROX','HIT','MISL'].map(n=>{const v=h.ann[n];return el('i',v>=5?'maj'+(v===5?' fl':''):v>=3?'min'+(v===3?' fl':''):'',n)}):[]);
 drawStrip();keys.forEach(paint);
}
for(const t in PAGES){const b=el('button','',PAGES[t][0]);b.dataset.t=t;b.onclick=()=>{tab=t;build()};$('tabs').append(b)}
const A=el('button','','Auto');A.id='auto';A.onclick=()=>{auto=!auto;if(auto&&lastAuto)tab=lastAuto;build()};$('tabs').append(A);
build();
phonebox.on('push',m=>{
 const p=m&&m.sc,a=m&&m['sc-ack'];
 if(!p){if(s.c||scAt){s={c:false,why:'sc-phonebox stopped'};scAt=0;draw()}}
 else if(p.at!==scAt){scAt=p.at;seen=Date.now();s=p.data;const w=want();
  if(w&&w!==lastAuto){lastAuto=w;if(auto&&tab!==w){tab=w;build();return}}
  draw()}
 if(a&&a.at!==ackAt){const first=!ackAt;ackAt=a.at;if(!first||Date.now()-a.at<3000){const k=keys.find(k=>NUM[k.a]===a.data.n);if(k)flash(k,a.data.ok?'ok':'err',a.data.msg)}}
});
setInterval(()=>{if(s.c)draw()},2000);
