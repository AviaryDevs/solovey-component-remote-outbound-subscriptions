import fs from 'node:fs'
import path from 'node:path'
import assert from 'node:assert/strict'
import {createHash} from 'node:crypto'
import {execFileSync} from 'node:child_process'
import {fileURLToPath} from 'node:url'

const root=fileURLToPath(new URL('../',import.meta.url))
const hash=bytes=>createHash('sha256').update(bytes).digest('hex')
const git=args=>execFileSync('git',args,{cwd:root,encoding:'utf8',maxBuffer:32*1024*1024}).trim()
assert.equal(process.env.GOWORK,'off','qualification requires GOWORK=off')
assert.ok((process.env.GOFLAGS??'').split(/\s+/).every(flag=>!flag||flag==='-mod=readonly'),'source qualification rejects Go flag substitution')
const projection='.github/solovey-sources.json'
const transitionFile='provenance/module-path-transition.json'
const {version,references,registryProjectionSHA256}=JSON.parse(fs.readFileSync(path.join(root,projection)))
assert.equal(version,1)
assert.equal(hash(JSON.stringify({version,references})),registryProjectionSHA256)
const identity=references['component-remote-outbound-subscriptions.module'],host=references['host.module']
assert.match(identity,/^github\.com\/[A-Za-z0-9-]+\/solovey-component-remote-outbound-subscriptions$/)
assert.match(host,/^github\.com\/[A-Za-z0-9-]+\/solovey-host$/)
const mod=JSON.parse(execFileSync('go',['mod','edit','-json'],{cwd:root,encoding:'utf8'}))
assert.equal(mod.Module.Path,identity)
assert.ok(!(mod.Replace??[]).length,'source module replacements are forbidden')
assert.deepEqual(Object.fromEntries((mod.Require??[]).map(item=>[item.Path,item.Version])),{[host]:'v0.12.12'},'unreviewed module requirements')
const source=JSON.parse(fs.readFileSync(path.join(root,'SOURCE_PROVENANCE.json')))
assert.equal(source.schema,'solovey.component.source-provenance/v1')
assert.equal(source.component,'remote-outbound-subscriptions')
assert.match(source.originalCommit,/^[a-f0-9]{40}$/)
assert.equal(hash(fs.readFileSync(path.join(root,'LICENSE'))),source.licenseSHA256,'original license changed')
git(['merge-base','--is-ancestor',source.filteredHistoryCommit,'HEAD'])
const base='89601beab5c460730d8ab60413493dd3a875fe2b'
const baselineBlob=name=>execFileSync('git',['show',`${base}:${name}`],{cwd:root})
git(['merge-base','--is-ancestor',base,'HEAD'])
assert.deepEqual(fs.readFileSync(path.join(root,'SOURCE_PROVENANCE.json')),baselineBlob('SOURCE_PROVENANCE.json'),'extraction evidence changed')
const sourceURL=new URL(source.originalRepository)
assert.equal(sourceURL.origin,'https://github.com')
const legacy=/^\/([A-Za-z0-9-]+)\/solovey-ui$/.exec(sourceURL.pathname)?.[1]
assert.ok(legacy,'missing the original source authority')
const knownModules=new Set([identity,host])
const reviewed=JSON.parse(fs.readFileSync(path.join(root,transitionFile)))
assert.deepEqual(Object.keys(reviewed).sort(),['authoredFiles','version'])
assert.equal(reviewed.version,1)
assert.deepEqual(Object.keys(reviewed.authoredFiles).sort(),['.github/workflows/source.yml','go.mod','go.sum','scripts/check-frontend.mjs','scripts/check-source.mjs'])
const transferFile='owner-transfer.json'
const policyFile='source-policy-transfer.json'
const policy=JSON.parse(fs.readFileSync(path.join(root,policyFile)))
assert.equal(policy.version,1)
assert.equal(policy.sourceRepository,'AviaryDevs/solovey-ui')
for(const sha of [policy.sourceCommit,policy.filteredHistory,policy.relocation])assert.match(sha,/^[a-f0-9]{40}$/)
const acceptedOwner='c1a00715e6a68ee4ade5f9de808b6d5972dbc63e'
git(['merge-base','--is-ancestor',acceptedOwner,'HEAD'])
git(['merge-base','--is-ancestor',policy.filteredHistory,policy.relocation])
git(['merge-base','--is-ancestor',policy.relocation,'HEAD'])
assert.deepEqual(Object.keys(policy.amended).sort(),['architecture/source_test.go','service/ports.go','service/source_health.go','service/subscriptions.go'])
assert.deepEqual(Object.keys(policy.tests),['domain/source_policies_test.go'])
assert.deepEqual(Object.keys(policy.adapted).sort(),Object.values(policy.files).sort())
const checked=new Set(['SOURCE_PROVENANCE.json',projection,transitionFile,transferFile,policyFile])
const amended=new Set()
function verify(name,expected){
 assert.ok(name&&!name.includes('..')&&!path.isAbsolute(name))
 const current=fs.readFileSync(path.join(root,name))
 let bytes=current
 if(Object.hasOwn(policy.amended,name)){
  assert.equal(hash(current),policy.amended[name],`reviewed policy integration drift: ${name}`)
  bytes=execFileSync('git',['show',`${acceptedOwner}:${name}`],{cwd:root})
  amended.add(name)
 }
 if(Object.hasOwn(reviewed.authoredFiles,name)){
  assert.equal(hash(baselineBlob(name)),expected,`historical source drift: ${name}`)
  assert.equal(hash(bytes),reviewed.authoredFiles[name],`reviewed namespace change drift: ${name}`)
 }else{
  let original=bytes
  const restore=module=>knownModules.has(module)?`github.com/${legacy}/${module.split('/')[2]}`:module
  if(name.endsWith('.go')){
   const text=bytes.toString('utf8')
   for(const module of knownModules)assert.ok(!text.includes(restore(module)),`old module path: ${name}`)
   const imports=/(^[ \t]*(?:import[ \t]+)?(?:[.\w]+[ \t]+)?")(github\.com\/[A-Za-z0-9-]+\/solovey-[a-z0-9-]+)(?=\/|")/gm
   original=text.replace(imports,(_match,lead,module)=>lead+restore(module))
   if(name==='architecture/source_test.go')original=original.replace(/github\.com\/[A-Za-z0-9-]+\/solovey-[a-z0-9-]+(?=\/|")/g,restore)
  }else if(name==='README.md'){
   original=bytes.toString('utf8').replace(/(?<=^The Go module is `)github\.com\/[A-Za-z0-9-]+\/solovey-[a-z0-9-]+(?=`)/m,restore)
  }
  assert.equal(hash(original),expected,`source drift: ${name}`)
 }
 assert.ok(!checked.has(name),`duplicate source mapping: ${name}`)
 checked.add(name)
}
for(const item of source.files)verify(item.destination,item.destinationSHA256)
for(const [name,expected] of Object.entries(source.authoredFiles))verify(name,expected)
const transfer=JSON.parse(fs.readFileSync(path.join(root,transferFile)))
assert.equal(transfer.version,1)
for(const sha of [transfer.sourceCommit,transfer.filteredHistory,transfer.relocation])assert.match(sha,/^[a-f0-9]{40}$/)
git(['merge-base','--is-ancestor',transfer.filteredHistory,transfer.relocation])
git(['merge-base','--is-ancestor',transfer.relocation,'HEAD'])
assert.deepEqual(Object.keys(transfer.adapted).sort(),Object.values(transfer.files).sort())
for(const [original,relocated] of Object.entries(transfer.files)){
 assert.equal(git(['rev-parse',transfer.filteredHistory+':'+original]),git(['rev-parse',transfer.relocation+':'+relocated]),relocated)
 assert.equal(hash(fs.readFileSync(path.join(root,relocated))),transfer.adapted[relocated],'reviewed settings adaptation drift: '+relocated)
 checked.add(relocated)
}
assert.deepEqual([...amended].sort(),Object.keys(policy.amended).sort())
for(const [original,relocated] of Object.entries(policy.files)){
 assert.ok(original.startsWith('components/remote-outbound-subscriptions/domain/'))
 assert.match(relocated,/^domain\/source_(?:file|headers|health)\.go$/)
 assert.equal(git(['rev-parse',`${policy.filteredHistory}:${original}`]),git(['rev-parse',`${policy.relocation}:${relocated}`]),relocated)
}
for(const [relocated,expected] of Object.entries({...policy.adapted,...policy.tests})){
 assert.ok(!checked.has(relocated),`duplicate policy source: ${relocated}`)
 assert.equal(hash(fs.readFileSync(path.join(root,relocated))),expected,`reviewed policy source drift: ${relocated}`)
 checked.add(relocated)
}
const metadataFile='source-metadata-transfer.json'
const metadata=JSON.parse(fs.readFileSync(path.join(root,metadataFile)))
assert.equal(metadata.version,1)
assert.equal(metadata.sourceRepository,'AviaryDevs/solovey-ui')
for(const sha of [metadata.sourceCommit,metadata.filteredHistory,metadata.relocation])assert.match(sha,/^[a-f0-9]{40}$/)
git(['merge-base','--is-ancestor',metadata.filteredHistory,metadata.relocation])
git(['merge-base','--is-ancestor',metadata.relocation,'HEAD'])
const metadataPath='domain/outbound_metadata.go'
assert.deepEqual(metadata.files,{['components/remote-outbound-subscriptions/'+metadataPath]:metadataPath})
assert.deepEqual(Object.keys(metadata.adapted),[metadataPath])
assert.deepEqual(Object.keys(metadata.tests),['domain/outbound_metadata_test.go'])
const original=Object.keys(metadata.files)[0]
assert.equal(git(['rev-parse',metadata.filteredHistory+':'+original]),git(['rev-parse',metadata.relocation+':'+metadataPath]),metadataPath)
checked.add(metadataFile)
for(const [name,expected] of Object.entries({...metadata.adapted,...metadata.tests})){
 assert.ok(!checked.has(name),'duplicate metadata source: '+name)
 assert.equal(hash(fs.readFileSync(path.join(root,name))),expected,'reviewed metadata source drift: '+name)
 checked.add(name)
}
const tracked=git(['ls-files','-z']).split('\0').filter(Boolean)
assert.deepEqual([...checked].sort(),[...tracked].sort(),'every tracked file needs a reviewed source identity')
assert.ok(!tracked.some(name=>name.includes('node_modules/')||name.startsWith('.frontend-check/')||name.startsWith('components/')),'generated or retired Product source included')
const output=execFileSync('go',['list','-deps','-test','-json','./...'],{cwd:root,encoding:'utf8',maxBuffer:24*1024*1024})
const packages=(output.match(/^{[\s\S]*?^}/gm)??[]).map(JSON.parse)
assert.ok(packages.length>0)
const allowed=new Set([identity,host,'golang.org/x/sys'])
for(const pkg of packages)if(pkg.Module){assert.ok(allowed.has(pkg.Module.Path),`unapproved dependency ${pkg.ImportPath}`);assert.ok(!pkg.Module.Replace,'source module substitution')}
for(const name of tracked.filter(name=>/\.(go|ts|vue)$/.test(name))) {
 const text=fs.readFileSync(path.join(root,name),'utf8')
 assert.ok(!/github\.com\/[^/]+\/solovey-ui\//i.test(text),`private Product dependency: ${name}`)
 assert.ok(!/from\s+['"]@\//.test(text),`private UI import: ${name}`)
 assert.ok(!/\b(?:M[026][A-C]?|R7|Wave|Phase|Goal)[-_]\w+/.test(text),`development-stage identifier: ${name}`)
}
const descriptor=JSON.parse(fs.readFileSync(path.join(root,'component.json')))
assert.equal(descriptor.id,'remote-outbound-subscriptions')
assert.equal(descriptor.delivery,'in-process')
assert.equal(descriptor.defaultEnabled,true)
assert.equal(descriptor.version,'1')
assert.equal(descriptor.database.schemaVersion,'3')
assert.equal(descriptor.database.migrationVersion,'3')
assert.deepEqual(descriptor.database.tables,['remote_outbound_subscriptions','remote_outbound_groups','remote_outbound_group_connections','remote_outbound_connections'])
assert.deepEqual(descriptor.database.settings,['subRemoteConversionPolicy','subRemoteGroupAdaptation'])
assert.deepEqual(descriptor.database.compatibilityRange,{minimumSchema:'1',maximumSchema:'3'})
assert.equal(hash(fs.readFileSync(path.join(root,'component.json'))),source.manifestSHA256)
// Review the complete retained history and current source; report object IDs only.
const objects=git(['rev-list','--objects','HEAD']).split('\n').filter(Boolean).map(line=>line.split(' ')[0])
const batch=execFileSync('git',['cat-file','--batch'],{cwd:root,input:objects.join('\n')+'\n',maxBuffer:128*1024*1024})
const rules=[/-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----/,/\b(?:gh[pousr]_[A-Za-z0-9]{36,255}|github_pat_[A-Za-z0-9_]{50,255})\b/,/\b(?:AKIA|ASIA)[A-Z0-9]{16}\b/,/\bxox[baprs]-[A-Za-z0-9-]{24,}\b/]
const findings=[];let offset=0,blobs=0
while(offset<batch.length){
 const end=batch.indexOf(10,offset);assert.ok(end>offset)
 const [oid,type,sizeText]=batch.subarray(offset,end).toString().split(' '),size=Number(sizeText)
 assert.ok(Number.isSafeInteger(size)&&size>=0)
 const bytes=batch.subarray(end+1,end+1+size);offset=end+size+2
 if(type==='blob'||type==='commit'){if(type==='blob')blobs++;const text=bytes.toString();if(rules.some(rule=>rule.test(text)))findings.push({object:oid,type})}
}
assert.deepEqual(findings,[],'potential secret in retained source history')
for(const name of tracked){const text=fs.readFileSync(path.join(root,name),'utf8');assert.ok(!rules.some(rule=>rule.test(text)),`potential secret in current source: ${name}`)}
console.log(JSON.stringify({status:'PASS',packages:packages.length,allowedModules:[...allowed],mappedSources:source.files.length,trackedFiles:tracked.length,privateProductImports:0,historyBlobsReviewed:blobs,secretFindings:0,filteredHistoryPreserved:true}))
