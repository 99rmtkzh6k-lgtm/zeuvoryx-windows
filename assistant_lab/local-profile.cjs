'use strict';
const {profile}=require('./core.cjs');
const KEY='zeuvoryx.assistant.profile.v1';

// Inject a per-user local storage implementation. A native adapter must bind
// this to the authenticated Windows profile; shared or failed storage is
// reported as unavailable rather than silently claiming persistent memory.
function openProfile(store){
 if(!store||typeof store.getItem!=='function'||typeof store.setItem!=='function'||typeof store.removeItem!=='function')
  throw new TypeError('Local profile storage unavailable');
 return {
  load(){
   try{
    const raw=store.getItem(KEY);
    if(raw===null)return {ok:true,value:profile({})};
    if(typeof raw!=='string'||raw.length>1024)throw Error('Invalid stored profile');
    const parsed=JSON.parse(raw);
    if(!parsed||Array.isArray(parsed)||typeof parsed!=='object')throw Error('Invalid stored profile');
    return {ok:true,value:profile(parsed)};
   }catch{return {ok:false,value:profile({})}}
  },
  save(raw){
   const value=profile(raw);
   if(!value.name)return {ok:false,value};
   try{store.setItem(KEY,JSON.stringify(value));return {ok:true,value};}
   catch{return {ok:false,value};}
  },
  forget(){
   try{store.removeItem(KEY);return true;}
   catch{return false;}
  }
 };
}
module.exports={openProfile,KEY};
