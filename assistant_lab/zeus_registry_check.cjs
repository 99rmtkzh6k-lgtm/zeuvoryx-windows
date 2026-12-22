'use strict';
const fs=require('node:fs');
const assert=require('node:assert/strict');
const {TARGETS}=require('./guide.js');
const registry=require('./zeus_registry.json');
assert.deepEqual(Object.fromEntries(registry.controls.map(x=>[x.id,x.selector])),TARGETS);
if(process.argv[2]){
 const html=fs.readFileSync(process.argv[2],'utf8');
 const controls=[...html.matchAll(/<(button|input|select|textarea)\b([^>]*)>/gi)].map(m=>({tag:m[1],attributes:m[2]}));
 console.log(JSON.stringify({coverage:'static HTML only; dynamic controls require DOM inventory',controls},null,2));
}else console.log('Guide registry matches '+registry.controls.length+' existing targets; full desktop coverage not established.');
