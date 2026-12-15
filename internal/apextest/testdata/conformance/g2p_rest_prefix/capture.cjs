// Run after seed.apex. NODE_PATH must include the Salesforce CLI's node_modules.
const { Org } = require('@salesforce/core');
const { ProxyAgent } = require('proxy-agent');
const { createHash } = require('node:crypto');
const https = require('node:https');
const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');

async function capture() {
    const org = await Org.create({ aliasOrUsername: process.argv[2] });
    await org.refreshAuth();
    const conn = org.getConnection();
    const agent = new ProxyAgent();
    async function read(resource) {
        assert(resource.startsWith('/services/data/'));
        const url = new URL(resource, conn.instanceUrl);
        return new Promise((resolve, reject) => {
            const req = https.get(url, {agent, headers: {
                Authorization: 'Bearer ' + conn.getConnectionOptions().accessToken,
                'Content-Type': 'application/json',
                'Sforce-Query-Options': 'batchSize=200'
            }}, response => {
                const parts = [];
                response.on('data', part => parts.push(part));
                response.on('error', reject);
                response.on('end', () => {
                    try { resolve([response.statusCode, JSON.parse(Buffer.concat(parts))]); }
                    catch { reject(new Error('Non-JSON response')); }
                });
            });
            req.on('error', reject);
        });
    }
    async function observe(api, route, name, query, col) {
        let next = '/services/data/v' + api + '/' + route + '?q=' + encodeURIComponent(query);
        const names = [], sizes = [];
        let first = true;
        const outerSizes = [];
        while (next) {
            const [status, response] = await read(next);
            if (status !== 200) {
                const code = response[0]?.errorCode;
                if (status !== 400 || !['MALFORMED_QUERY','INVALID_FIELD','UNSUPPORTED_API_VERSION'].includes(code)) throw new Error([name,status,/^[A-Z_]+$/.test(code)?code:'unknown'].join('/'));
                return [api,route,name,status,code,'-'];
            }
            let body = response;
            if (first && col === 'LastName') {
                assert.equal(body.records.length,1);
                outerSizes.push(1);
                let outer = body;
                while (!outer.done) {
                    const [outerStatus, more] = await read(outer.nextRecordsUrl);
                    assert.equal(outerStatus,200);
                    assert.equal(more.records.length,0);
                    outerSizes.push(0);
                    outer = more;
                }
                body = body.records[0].Contacts;
            }
            first = false;
            for (const rec of body.records) {
                assert(/^Qzr\d{3}$/.test(rec[col]));
                names.push(rec[col]);
            }
            sizes.push(body.records.length);
            next = body.nextRecordsUrl;
            assert.equal(body.done, !next);
        }
        return [api,route,name,200,(outerSizes.length ? outerSizes.join(',')+'/' : '')+sizes.join(','),createHash('sha256').update(names.join(',')).digest('hex')];
    }
    const cases = fs.readFileSync(path.join(__dirname, 'cases.tsv'),'utf8').trimEnd().split('\n').slice(1).map(line => line.split('\t'));
    const rows = ['api\troute\tcase\tstatus\tpage_sizes_or_error\tnames_sha256'];
    for (let api = 50; api <= 68; api++) {
        for (const route of ['query','queryAll']) {
            for (let i=0; i<cases.length; i+=8) {
                const batch = await Promise.all(cases.slice(i,i+8).map(args => observe(api+'.0',route,...args)));
                rows.push(...batch.map(row => row.join('\t')));
            }
        }
        console.log('Captured REST API',api);
    }
    fs.writeFileSync(path.join(__dirname, 'org.tsv'), rows.join('\n')+'\n');
    agent.destroy();
}
capture().catch(error => { console.error('Capture failed',error.name, error.message.match(/^[A-Za-z0-9_/ -]+$/)?.[0] || '', error.stack.match(/capture.cjs:(\d+)/)?.[1]); process.exitCode=1; });
