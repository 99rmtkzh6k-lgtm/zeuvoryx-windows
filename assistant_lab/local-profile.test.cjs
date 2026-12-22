'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const {openProfile,KEY}=require('./local-profile.cjs');
function store(){
 const m=new Map();
 return {getItem:k=>m.get(k)??null,setItem:(k,v)=>m.set(k,v),removeItem:k=>m.delete(k)};
}
test('profile survives reopening and only approved fields are saved',()=>{
 const s=store();
 assert.equal(openProfile(s).save({name:'Leonardo',voice:true,password:'not stored'}).ok,true);
 assert.deepEqual(openProfile(s).load().value,{name:'Leonardo',voice:true,reminders:true});
 assert.equal(s.getItem(KEY).includes('password'),false);
});
test('forget removes remembered identity',()=>{
 const s=store(),p=openProfile(s);p.save({name:'Leonardo'});assert.equal(p.forget(),true);
 assert.equal(openProfile(s).load().value.name,'');
});
test('unavailable persistence is not presented as success',()=>{
 const p=openProfile({getItem(){throw Error()},setItem(){throw Error()},removeItem(){throw Error()}});
 assert.equal(p.load().ok,false);assert.equal(p.save({name:'Leonardo'}).ok,false);assert.equal(p.forget(),false);
});
test('invalid or corrupted profile rejected',()=>{
 const s=store(),p=openProfile(s);s.setItem(KEY,'{broken');
 assert.equal(p.load().ok,false);assert.equal(p.save({name:'<script>'}).ok,false);
});
