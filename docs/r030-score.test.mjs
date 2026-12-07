import test from 'node:test';import assert from 'node:assert/strict';import {outcome,wilson} from './r030-score.mjs';
test('exact case, malformed outputs and tool failures retain the denominator',()=>{
 assert.equal(outcome('Ab0cZ1','Ab0cZ1').exact,1);
 assert.equal(outcome('Ab0cZ1','ab0cZ1').exact,0);assert.equal(outcome('Ab0cZ1','ab0cZ1').cases,1);
 assert.equal(outcome('Ab0cZ1','Ab0 cZ1').malformed,1);
 assert.equal(outcome('Ab0cZ1','',true).failed,1);assert.equal(outcome('Ab0cZ1','',true).edits,6);
 assert.equal(outcome('Ab0cZ1','Ab0cZ1',true).exact,0);assert.ok(wilson(0,60)[1]>0);
});
