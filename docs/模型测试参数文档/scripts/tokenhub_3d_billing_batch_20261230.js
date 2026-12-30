#!/usr/bin/env node
/**
 * TokenHub 3D 参数覆盖与扣费测试，v1.1.3。
 * 用例对应 3D模型测试参数文档.md 与 3D模型价格配置说明.md。
 * API Key 从环境变量 THREED_TEST_API_KEY 读取，不写进文件。
 */
'use strict';

const http = require('http');
const fs = require('fs');
const path = require('path');
const { execFileSync } = require('child_process');

const HOST = '127.0.0.1';
const PORT = 9006;
const API_KEY = process.env.THREED_TEST_API_KEY;
if (!API_KEY) {
  console.error('缺少 THREED_TEST_API_KEY');
  process.exit(1);
}

const IMG = 'https://seekingliren.oss-cn-hangzhou.aliyuncs.com/admin/uploads/1785809772583-jq2pzivz.jpeg';
const OUT_DIR = path.join(__dirname, '..', '模型测试结果记录文档', '20261230-TokenHub-3D扣费-v1.1.3');
const SUBMIT_PER_SECOND = 1;
const POLL_CONCURRENCY = 1;
const POLL_INTERVAL_MS = 8000;
const POLL_TIMEOUT_MS = 25 * 60 * 1000;
const DONE = new Set(['SUCCESS', 'FAILURE', 'FAILED', 'FAIL', 'CANCELLED']);
const QUOTA_PER_UNIT = 500000;
const USD_CNY = 7.3;

const PRICE = {
  hy3d: 0.01644,
  tripo: 0.009589,
  hi3d: 0.020904,
};

function creditBase(modelPrice) {
  return Math.trunc(modelPrice * QUOTA_PER_UNIT);
}

function creditPreQuota(credits, modelPrice) {
  return Math.trunc(creditBase(modelPrice) * credits);
}

function creditFinalQuota(credits, modelPrice) {
  return Math.trunc(credits * modelPrice * QUOTA_PER_UNIT);
}

function rodinQuota(expr) {
  return Math.round(expr / 1_000_000 * QUOTA_PER_UNIT);
}

const RODIN = {
  medium: rodinQuota(372603),
  high: rodinQuota(745205),
  low12k: rodinQuota(1863014),
  high12k: rodinQuota(2235616),
};

function imgMeta(extra = {}) {
  return { images: [{ url: IMG }], ...extra };
}

const CASES = [
  { n: 1, model: 'hy-3d-3.6', name: '图生默认', family: 'hy3d', credits: 45, tier: '图生默认 4K 带纹理，预估 45 积分', vars: { prompt: '未传', images: '1 张', geometry_only: '未传', tex_res: '未传，默认 4k' }, body: { metadata: imgMeta({ enable_pbr: true }) } },
  { n: 2, model: 'hy-3d-3.6', name: '文生默认', family: 'hy3d', credits: 50, tier: '文生默认 4K 带纹理，预估 50 积分', vars: { prompt: '一只卡通小猫', images: '未传', geometry_only: '未传', tex_res: '未传，默认 4k' }, body: { metadata: { prompt: '一只卡通小猫' } } },
  { n: 3, model: 'hy-3d-3.6', name: '图生白模', family: 'hy3d', credits: 25, tier: '图生 Geometry，预估 25 积分', vars: { prompt: '未传', images: '1 张', geometry_only: 'true', tex_res: '未传' }, body: { metadata: imgMeta({ geometry_only: true }) } },
  { n: 4, model: 'hy-3d-3.6', name: '图生8k', family: 'hy3d', credits: 60, tier: '图生 tex_res=8k，预估 60 积分', vars: { prompt: '未传', images: '1 张', geometry_only: '未传', tex_res: '8k' }, body: { metadata: imgMeta({ tex_res: '8k' }) } },
  { n: 5, model: 'hy-3d-3.6-flash', name: '图生默认', family: 'hy3d', credits: 25, tier: '图生默认带纹理，预估 25 积分', vars: { prompt: '未传', images: '1 张', geometry_only: '未传', tex_res: '未传，默认 4k' }, body: { metadata: imgMeta() } },
  { n: 6, model: 'hy-3d-3.6-flash', name: '文生默认', family: 'hy3d', credits: 30, tier: '文生默认带纹理，预估 30 积分', vars: { prompt: '一只卡通小猫', images: '未传', geometry_only: '未传', tex_res: '未传' }, body: { metadata: { prompt: '一只卡通小猫' } } },
  { n: 7, model: 'hy-3d-3.6-flash', name: '图生白模', family: 'hy3d', credits: 10, tier: '图生 Geometry，预估 10 积分', vars: { prompt: '未传', images: '1 张', geometry_only: 'true', tex_res: '未传' }, body: { metadata: imgMeta({ geometry_only: true }) } },
  { n: 8, model: 'hy-3d-express', name: '文生默认', family: 'hy3d', credits: 15, tier: '文生默认，预估 15 积分', vars: { prompt: '一只卡通小猫', images: '未传', enable_pbr: '未传', file_format: 'glb' }, body: { metadata: { prompt: '一只卡通小猫', file_format: 'glb' } } },
  { n: 9, model: 'hy-3d-express', name: '文生PBR', family: 'hy3d', credits: 25, tier: 'enable_pbr=true，预估 25 积分', vars: { prompt: '一只卡通小猫', images: '未传', enable_pbr: 'true', file_format: 'glb' }, body: { metadata: { prompt: '一只卡通小猫', enable_pbr: true, file_format: 'glb' } } },
  { n: 10, model: 'hy-3d-polygen-image', name: '图生低模', family: 'hy3d', credits: 50, tier: '固定 50 积分', vars: { images: '1 张', face_count: '8000', polygon_type: 'triangle' }, body: { metadata: imgMeta({ face_count: 8000, polygon_type: 'triangle' }) } },
  { n: 11, model: 'hy-3d-polygen-image-3.0', name: '图生低模', family: 'hy3d', credits: 10, tier: '固定 10 积分', vars: { images: '1 张', face_count: '8000', polygon_type: 'triangle' }, body: { metadata: imgMeta({ face_count: 8000, polygon_type: 'triangle' }) } },
  { n: 12, model: 'hy-3d-polygen-flash-image-3.0', name: '图生低模', family: 'hy3d', credits: 8, tier: '固定 8 积分', vars: { images: '1 张', face_count: '8000', polygon_type: 'triangle' }, body: { metadata: imgMeta({ face_count: 8000, polygon_type: 'triangle' }) } },
  { n: 13, model: 'miora-3d-t1', name: '图生默认', family: 'hy3d', credits: 35, tier: '固定预估 35 积分', vars: { prompt: '未传', images: '1 张', geometry_only: '未传' }, body: { metadata: imgMeta() } },
  { n: 14, model: 'miora-3d-1.2', name: '图生默认', family: 'hy3d', credits: 25, tier: '固定预估 25 积分', vars: { prompt: '未传', images: '1 张', geometry_only: '未传' }, body: { metadata: imgMeta() } },
  { n: 15, model: 'tripo-3d-3.5', name: '文生默认', family: 'tripo', credits: 40, tier: '文生带纹理，预估 40 积分', vars: { prompt: '一只可爱的小猫', images: '未传', geometry_only: '未传', quality_level: '未传' }, body: { metadata: { prompt: '一只可爱的小猫' } } },
  { n: 16, model: 'tripo-3d-3.5', name: '文生白模', family: 'tripo', credits: 30, tier: 'geometry_only=true，预估 30 积分', vars: { prompt: '一只可爱的小猫', images: '未传', geometry_only: 'true', quality_level: '未传' }, body: { metadata: { prompt: '一只可爱的小猫', geometry_only: true } } },
  { n: 17, model: 'tripo-3d-3.5', name: '文生detailed', family: 'tripo', credits: 55, tier: 'quality_level=detailed，预估 55 积分', vars: { prompt: '一只可爱的小猫', images: '未传', geometry_only: '未传', quality_level: 'detailed' }, body: { metadata: { prompt: '一只可爱的小猫', quality_level: 'detailed' } } },
  { n: 18, model: 'tripo-3d-3.1', name: '文生默认', family: 'tripo', credits: 20, tier: '文生带纹理，预估 20 积分', vars: { prompt: '一只可爱的小猫', images: '未传', geometry_only: '未传', polygon_type: '未传' }, body: { metadata: { prompt: '一只可爱的小猫' } } },
  { n: 19, model: 'tripo-3d-3.1', name: '图生默认', family: 'tripo', credits: 30, tier: '图生带纹理，预估 30 积分', vars: { prompt: '未传', images: '1 张', geometry_only: '未传', polygon_type: '未传' }, body: { metadata: imgMeta() } },
  { n: 20, model: 'tripo-3d-3.1', name: '文生白模', family: 'tripo', credits: 10, tier: '文生 Geometry，预估 10 积分', vars: { prompt: '一只可爱的小猫', images: '未传', geometry_only: 'true', polygon_type: '未传' }, body: { metadata: { prompt: '一只可爱的小猫', geometry_only: true } } },
  { n: 21, model: 'tripo-3d-3.1', name: '文生四边面', family: 'tripo', credits: 25, tier: 'polygon_type=quadrilateral，预估 25 积分', vars: { prompt: '一只可爱的小猫', images: '未传', geometry_only: '未传', polygon_type: 'quadrilateral' }, body: { metadata: { prompt: '一只可爱的小猫', polygon_type: 'quadrilateral' } } },
  { n: 22, model: 'tripo-3d-p1', name: '文生默认', family: 'tripo', credits: 40, tier: '文生带纹理，预估 40 积分', vars: { prompt: '一只可爱的小猫', images: '未传', geometry_only: '未传' }, body: { metadata: { prompt: '一只可爱的小猫' } } },
  { n: 23, model: 'tripo-3d-p1', name: '文生白模', family: 'tripo', credits: 30, tier: '文生 Geometry，预估 30 积分', vars: { prompt: '一只可爱的小猫', images: '未传', geometry_only: 'true' }, body: { metadata: { prompt: '一只可爱的小猫', geometry_only: true } } },
  { n: 24, model: 'tripo-3d-p2', name: '图生默认', family: 'tripo', credits: 110, tier: '图生带纹理，预估 110 积分', vars: { prompt: '未传', images: '1 张', geometry_only: '未传' }, body: { metadata: imgMeta() } },
  { n: 25, model: 'tripo-3d-p2', name: '图生白模', family: 'tripo', credits: 100, tier: '图生 Geometry，预估 100 积分', vars: { prompt: '未传', images: '1 张', geometry_only: 'true' }, body: { metadata: imgMeta({ geometry_only: true }) } },
  { n: 26, model: 'hi3d-3.0', name: '图生默认', family: 'hi3d', credits: 45, tier: '默认 2048quality 带纹理和 PBR，预估 45 积分', vars: { images: '1 张', resolution: '未传，默认 2048quality', geometry_only: '未传', enable_pbr: '未传，默认开' }, body: { metadata: imgMeta({ file_format: 'glb' }) } },
  { n: 27, model: 'hi3d-3.0', name: '图生白模', family: 'hi3d', credits: 30, tier: 'geometry_only=true，预估 30 积分', vars: { images: '1 张', resolution: '未传', geometry_only: 'true', enable_pbr: '未传' }, body: { metadata: imgMeta({ geometry_only: true, file_format: 'glb' }) } },
  { n: 28, model: 'hi3d-3.0', name: '图生2048master', family: 'hi3d', credits: 145, tier: 'resolution=2048master 带纹理和 PBR，预估 145 积分', vars: { images: '1 张', resolution: '2048master', geometry_only: '未传', enable_pbr: '未传，默认开' }, body: { metadata: imgMeta({ resolution: '2048master', file_format: 'glb' }) } },
  { n: 29, model: 'hi3d-2.1', name: '图生默认', family: 'hi3d', credits: 45, tier: '默认 1536pro 带纹理和 PBR，预估 45 积分', vars: { images: '1 张', resolution: '1536pro', geometry_only: '未传', enable_pbr: '未传，默认开' }, body: { metadata: imgMeta({ resolution: '1536pro', file_format: 'glb' }) } },
  { n: 30, model: 'hi3d-2.1', name: '图生1536fast', family: 'hi3d', credits: 25, tier: 'resolution=1536fast 带纹理和 PBR，预估 25 积分', vars: { images: '1 张', resolution: '1536fast', geometry_only: '未传', enable_pbr: '未传，默认开' }, body: { metadata: imgMeta({ resolution: '1536fast', file_format: 'glb' }) } },
  { n: 31, model: 'hi3d-2.1', name: '图生白模', family: 'hi3d', credits: 30, tier: 'geometry_only=true，预估 30 积分', vars: { images: '1 张', resolution: '未传', geometry_only: 'true', enable_pbr: '未传' }, body: { metadata: imgMeta({ geometry_only: true, file_format: 'glb' }) } },
  { n: 32, model: 'rodin-gen-3d-2.5', name: '图生默认Medium', family: 'rodin', expectQuota: RODIN.medium, tier: '默认 Medium，2.72 元/次', vars: { prompt: '未传', images: '1 张', tier: '未传，默认 Medium', quality_level: '未传', texture_mode: '未传' }, body: { metadata: imgMeta({ file_format: 'glb' }) } },
  { n: 33, model: 'rodin-gen-3d-2.5', name: '图生High', family: 'rodin', expectQuota: RODIN.high, tier: 'tier=Gen-2.5-High，5.44 元/次', vars: { prompt: '未传', images: '1 张', tier: 'Gen-2.5-High', quality_level: '未传', texture_mode: '未传' }, body: { metadata: imgMeta({ file_format: 'glb', tier: 'Gen-2.5-High' }) } },
  { n: 34, model: 'rodin-gen-3d-2.5', name: 'quality_level高档', family: 'rodin', expectQuota: RODIN.high, tier: '不传 tier，quality_level=high，5.44 元/次', vars: { prompt: '未传', images: '1 张', tier: '未传', quality_level: 'high', texture_mode: '未传' }, body: { metadata: imgMeta({ file_format: 'glb', quality_level: 'high' }) } },
  { n: 35, model: 'rodin-gen-3d-2.5', name: '低档12K', family: 'rodin', expectQuota: RODIN.low12k, tier: '默认 Medium + texture_mode=extreme-high，13.60 元/次', vars: { prompt: '未传', images: '1 张', tier: '未传', quality_level: '未传', texture_mode: 'extreme-high' }, body: { metadata: imgMeta({ file_format: 'glb', texture_mode: 'extreme-high' }) } },
  { n: 36, model: 'rodin-gen-3d-2.5', name: '高档12K', family: 'rodin', expectQuota: RODIN.high12k, tier: 'tier=Gen-2.5-High + texture_mode=extreme-high，16.32 元/次', vars: { prompt: '未传', images: '1 张', tier: 'Gen-2.5-High', quality_level: '未传', texture_mode: 'extreme-high' }, body: { metadata: imgMeta({ file_format: 'glb', tier: 'Gen-2.5-High', texture_mode: 'extreme-high' }) } },
];

for (const c of CASES) {
  if (c.family !== 'rodin') {
    c.modelPrice = PRICE[c.family];
    c.expectQuota = creditPreQuota(c.credits, c.modelPrice);
  }
}

function request(method, urlPath, body) {
  return new Promise((resolve, reject) => {
    const payload = body ? JSON.stringify(body) : null;
    const started = Date.now();
    const req = http.request({
      host: HOST, port: PORT, method, path: urlPath, timeout: 120000,
      headers: {
        Authorization: `Bearer ${API_KEY}`,
        'Content-Type': 'application/json',
        ...(payload ? { 'Content-Length': Buffer.byteLength(payload) } : {}),
      },
    }, (res) => {
      const chunks = [];
      res.on('data', (c) => chunks.push(c));
      res.on('end', () => {
        const text = Buffer.concat(chunks).toString('utf8');
        let json = null;
        try { json = JSON.parse(text); } catch { json = { raw: text.slice(0, 4000) }; }
        resolve({
          status: res.statusCode,
          json,
          elapsedMs: Date.now() - started,
          requestId: res.headers['x-oneapi-request-id'] || '',
        });
      });
    });
    req.on('error', reject);
    req.on('timeout', () => req.destroy(new Error('request timeout')));
    if (payload) req.write(payload);
    req.end();
  });
}

function sleep(ms) { return new Promise((r) => setTimeout(r, ms)); }

async function pool(items, limit, worker) {
  const ret = new Array(items.length);
  let i = 0;
  async function run() {
    while (i < items.length) {
      const idx = i++;
      ret[idx] = await worker(items[idx], idx);
    }
  }
  await Promise.all(Array.from({ length: Math.min(limit, items.length) }, run));
  return ret;
}

async function paced(items, perSecond, worker) {
  const gap = 1000 / perSecond;
  const t0 = Date.now();
  const ret = new Array(items.length);
  await Promise.all(items.map(async (item, idx) => {
    const wait = t0 + idx * gap - Date.now();
    if (wait > 0) await sleep(wait);
    ret[idx] = await worker(item, idx);
  }));
  return ret;
}

function amountOfQuota(quota) {
  return (quota / QUOTA_PER_UNIT * USD_CNY).toFixed(6);
}

function quotaOfAmount(amount) {
  const n = Number(amount);
  if (!Number.isFinite(n) || amount === '') return null;
  return Math.round(n / USD_CNY * QUOTA_PER_UNIT);
}

function fmt(n) {
  if (n == null || n === '' || Number.isNaN(n)) return '-';
  return Number(n).toLocaleString('en-US');
}

function now() {
  return new Date().toLocaleString('zh-CN', { hour12: false, timeZone: 'Asia/Shanghai' });
}

function taskIdOf(json) {
  return json?.task_id || json?.data?.task_id || json?.id || '';
}

function statusOf(json) {
  return String(json?.status || json?.data?.status || '').toUpperCase();
}

function amountOf(json) {
  return json?.amount || json?.data?.amount || '';
}

function creditsOf(json) {
  const usage = json?.usage || json?.data?.usage || {};
  return usage.credits != null ? usage.credits : null;
}

function filesOf(json) {
  return Array.isArray(json?.files) ? json.files : (Array.isArray(json?.data?.files) ? json.data.files : []);
}

function fileFor(c) {
  const safe = `${String(c.n).padStart(2, '0')}-${c.model}-${c.name}`.replace(/[^\w.\-\u4e00-\u9fa5]+/g, '-');
  return path.join(OUT_DIR, `${safe}.md`);
}

function shrink(value, depth = 0) {
  if (depth > 8) return value;
  if (typeof value === 'string') {
    if (value.length > 400 && !value.startsWith('http')) {
      return `${value.slice(0, 80)}…（已截断，原长 ${value.length}）`;
    }
    return value;
  }
  if (Array.isArray(value)) return value.map((v) => shrink(v, depth + 1));
  if (value && typeof value === 'object') {
    const out = {};
    for (const [k, v] of Object.entries(value)) out[k] = shrink(v, depth + 1);
    return out;
  }
  return value;
}

function dump(value) {
  return JSON.stringify(shrink(value), null, 2);
}

function psql(sql) {
  return execFileSync('docker', [
    'exec', 'new-api-dev-pg', 'psql', '-U', 'root', '-d', 'new-api', '-t', '-A', '-c', sql,
  ], { encoding: 'utf8' }).trim();
}

function fetchTaskRow(taskId) {
  if (!taskId || !/^task_[A-Za-z0-9]+$/.test(taskId)) return null;
  try {
    const out = psql(`SELECT json_build_object('quota', quota, 'status', status, 'fail_reason', fail_reason, 'upstream_response', upstream_response, 'data', data)::text FROM tasks WHERE task_id = '${taskId}'`);
    if (!out) return null;
    return JSON.parse(out);
  } catch {
    return null;
  }
}

function fetchLogsByRequest(requestId, taskId) {
  const clauses = [];
  if (requestId) clauses.push(`request_id = '${requestId.replace(/'/g, '')}'`);
  if (taskId) clauses.push(`other LIKE '%${taskId.replace(/'/g, '')}%'`);
  if (!clauses.length) return [];
  try {
    const out = psql(`SELECT COALESCE(json_agg(row_to_json(t) ORDER BY id), '[]'::json)::text FROM (SELECT id, user_id, created_at, type, content, username, token_name, model_name, quota, prompt_tokens, completion_tokens, use_time, is_stream, channel_id, channel_name, token_id, "group", ip, request_id, other FROM logs WHERE ${clauses.join(' OR ')}) t`);
    return JSON.parse(out || '[]');
  } catch {
    return [];
  }
}

function actualCreditsFrom(record) {
  const q = creditsOf(record.poll?.json);
  if (q != null && Number(q) > 0 && record.finalStatus === 'SUCCESS') {
    const raw = record.taskRow?.data || record.upstream || {};
    const consumed = Number(raw.credits_consumed || raw.result_credit_consumed || 0);
    if (consumed > 0) return consumed;
  }
  const raw = record.taskRow?.data || record.upstream || {};
  const consumed = Number(raw.credits_consumed || raw.result_credit_consumed || 0);
  return consumed > 0 ? consumed : null;
}

function expectedFinalQuota(c, record) {
  if (record.finalStatus !== 'SUCCESS') return 0;
  if (c.family === 'rodin') return c.expectQuota;
  const actual = actualCreditsFrom(record);
  if (actual != null) return creditFinalQuota(actual, c.modelPrice);
  return c.expectQuota;
}

function settleNote(c) {
  if (c.family === 'rodin') return '按档位表达式预扣，成功后不按积分重算';
  return '按预估积分预扣，成功后按查询返回的实际积分多退少补';
}

function buildReport(c, record) {
  const lines = [];
  lines.push(`# ${c.n}. ${c.model} ${c.name}`);
  lines.push('');
  lines.push('> 本文件由 `tokenhub_3d_billing_batch_20261230.js` 生成。价格见 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md)。');
  lines.push('');
  lines.push(`> 执行时间：${record.startedAt}  |  模型：\`${c.model}\`  |  档位：${c.tier}`);
  lines.push('');
  lines.push('### 调用参数');
  lines.push('```json');
  lines.push(dump({ model: c.model, ...c.body }));
  lines.push('```');
  lines.push('');

  lines.push('### 价格变量核对');
  lines.push('| 变量 | 请求值 | 说明 |');
  lines.push('|---|---|---|');
  for (const [k, v] of Object.entries(c.vars || {})) {
    lines.push(`| ${k} | ${v} | 本用例计价相关参数 |`);
  }
  if (c.credits != null) lines.push(`| 预估积分 | ${c.credits} | 适配器 EstimateBilling |`);
  lines.push('');

  lines.push('### 预期扣费');
  lines.push('| 项目 | 值 |');
  lines.push('|---|---|');
  lines.push('| 预期 HTTP 状态 | 200 |');
  lines.push(`| 预期预扣 Quota | **${fmt(c.expectQuota)}** |`);
  lines.push(`| 预期预扣 USD | $${(c.expectQuota / QUOTA_PER_UNIT).toFixed(4)} |`);
  lines.push(`| 预期预扣 RMB | ¥${amountOfQuota(c.expectQuota)} |`);
  lines.push(`| 结算方式 | ${settleNote(c)} |`);
  lines.push('');

  const httpOk = record.submit?.status === 200 ? '✅' : '❌';
  lines.push('### 提交结果');
  lines.push('| 项目 | 值 |');
  lines.push('|---|---|');
  lines.push(`| HTTP 状态 | ${record.submit?.status ?? '-'}（预期 200）${httpOk} |`);
  lines.push(`| 耗时 | ${record.submit ? (record.submit.elapsedMs / 1000).toFixed(2) : '-'}s |`);
  lines.push(`| task_id | \`${record.taskId || '-'}\` |`);
  lines.push(`| request_id | ${record.requestId || '-'} |`);
  lines.push('');
  lines.push('```json');
  lines.push(dump(record.submit?.json ?? null));
  lines.push('```');
  lines.push('');

  const preQuota = record.preQuota;
  const preMatch = preQuota === c.expectQuota ? '✅ 符合' : '❌ 不符';
  lines.push('### 扣费分析（提交时）');
  lines.push('| 项目 | Quota | RMB |');
  lines.push('|---|---|---|');
  lines.push(`| 任务首次查询 amount | ${fmt(record.earlyQuota)} | ${record.earlyAmount || '-'} |`);
  lines.push(`| 消费日志 Quota | ${fmt(record.logQuota)} | ${record.logQuota != null ? amountOfQuota(record.logQuota) : '-'} |`);
  lines.push(`| **预扣金额** | **${fmt(preQuota)}** | **${preQuota != null ? `¥${amountOfQuota(preQuota)}` : '-'}** |`);
  lines.push(`| 预期扣减 | ${fmt(c.expectQuota)} | ¥${amountOfQuota(c.expectQuota)} |`);
  lines.push(`| 预扣是否符合 | ${record.submit?.status === 200 ? preMatch : '❌ 提交失败'} | — |`);
  lines.push(`| 分组倍率 | ${record.groupRatio ?? '-'} | — |`);
  lines.push('');

  if (record.poll) {
    const data = record.poll.json || {};
    const files = filesOf(data);
    const urls = files.map((it) => `${it.format || 'file'}: ${it.url}`).filter((s) => s.includes('http'));
    lines.push('### 任务轮询');
    lines.push('| 项目 | 值 |');
    lines.push('|---|---|');
    lines.push(`| 最终状态 | **${record.finalStatus || '-'}** |`);
    lines.push(`| 轮询次数 | ${record.polls} |`);
    lines.push(`| 完成耗时 | ${(record.pollElapsedMs / 1000).toFixed(1)}s |`);
    lines.push(`| progress | ${data.progress || '-'} |`);
    lines.push(`| 输出文件数 | ${files.length} |`);
    lines.push(`| 查询 credits | ${creditsOf(data) ?? '-'} |`);
    lines.push(`| 上游实际积分 | ${actualCreditsFrom(record) ?? '-'} |`);
    lines.push('');
    if (urls.length) lines.push(`**模型文件**: ${urls.join('  \n')}`, '');
    if (data.fail_reason) lines.push(`**失败原因**: ${data.fail_reason}`, '');

    const finalAmount = amountOf(data);
    const finalQuota = record.taskRow?.quota != null ? Number(record.taskRow.quota) : quotaOfAmount(finalAmount);
    const expectFinal = expectedFinalQuota(c, record);
    let diff = '-';
    if (preQuota != null && finalQuota != null) {
      const delta = finalQuota - preQuota;
      const deltaRmb = (delta / QUOTA_PER_UNIT * USD_CNY);
      if (delta === 0) diff = '¥0.000000（无差额）';
      else if (delta > 0) diff = `+¥${deltaRmb.toFixed(6)}（补扣）`;
      else diff = `-¥${(-deltaRmb).toFixed(6)}（退还）`;
    }
    let finalNote = '';
    if (record.finalStatus && record.finalStatus !== 'SUCCESS') {
      finalNote = finalQuota === 0 ? '✅ 失败已退款' : '❌ 失败后仍有扣费';
    } else if (finalQuota != null && finalQuota === expectFinal) {
      finalNote = '✅ 最终扣费符合预期';
    } else if (finalQuota != null) {
      finalNote = `❌ 最终扣费不符合预期，按实际积分应为 ${fmt(expectFinal)}`;
    }

    lines.push('#### 最终结算（多退少补）');
    lines.push('| 项目 | Quota | RMB |');
    lines.push('|---|---|---|');
    lines.push(`| 预扣金额 | ${fmt(preQuota)} | ${preQuota != null ? `¥${amountOfQuota(preQuota)}` : '-'} |`);
    lines.push(`| 平台记录最终消费 | ${fmt(finalQuota)} | ${finalAmount ? `**¥${finalAmount}**` : '-'} |`);
    lines.push(`| 按实际用量应付 | ${fmt(expectFinal)} | ¥${amountOfQuota(expectFinal)} |`);
    lines.push(`| 差额 | — | ${diff} |`);
    lines.push(`| 最终扣费是否符合 | ${finalNote || '-'} | — |`);
    lines.push('');

    if (record.upstream) {
      lines.push('#### 原始上游响应');
      lines.push('```json');
      lines.push(dump(record.upstream));
      lines.push('```');
      lines.push('');
    }

    lines.push('#### 网关查询响应');
    lines.push('```json');
    lines.push(dump(record.poll.json));
    lines.push('```');
    lines.push('');
  }

  lines.push('### 消费日志');
  lines.push('```json');
  lines.push(dump(record.logs || []));
  lines.push('```');
  lines.push('');
  return lines.join('\n');
}

function writeCase(c, record) {
  fs.writeFileSync(fileFor(c), buildReport(c, record));
}

async function pollOne(record) {
  const deadline = Date.now() + POLL_TIMEOUT_MS;
  const t0 = Date.now();
  let last = null;
  while (Date.now() < deadline) {
    record.polls++;
    const r = await request('GET', `/v1/3d/generations/${encodeURIComponent(record.taskId)}`);
    last = r;
    if (record.polls === 1) {
      record.earlyAmount = amountOf(r.json);
      record.earlyQuota = quotaOfAmount(record.earlyAmount);
    }
    const status = statusOf(r.json);
    if (DONE.has(status)) {
      record.finalStatus = status;
      record.poll = r;
      break;
    }
    await sleep(POLL_INTERVAL_MS);
  }
  record.pollElapsedMs = Date.now() - t0;
  if (!record.finalStatus) {
    record.finalStatus = 'TIMEOUT';
    record.poll = last;
  }
  return record;
}

async function attachLogs(record) {
  for (let i = 0; i < 4; i++) {
    record.logs = fetchLogsByRequest(record.requestId, record.taskId);
    if (record.logs.length) break;
    await sleep(400);
  }
  const pre = (record.logs || []).find((l) => l.type === 2 && l.request_id) || (record.logs || []).find((l) => l.type === 2) || null;
  record.logQuota = pre ? Number(pre.quota) : null;
  if (pre && pre.other) {
    try { record.groupRatio = JSON.parse(pre.other).group_ratio; } catch { record.groupRatio = null; }
  }
  record.preQuota = record.logQuota != null ? record.logQuota : record.earlyQuota;
}

function selectedCases() {
  const raw = process.env.THREED_TEST_CASES;
  if (!raw) return CASES;
  const wanted = new Set(raw.split(',').map((s) => Number(s.trim())).filter((n) => n > 0));
  return CASES.filter((c) => wanted.has(c.n));
}

function finalMarkOf(r) {
  if (!r.taskId) return '未结算';
  if (!r.finalStatus || r.finalStatus === '未提交') return '未完成';
  const finalQuota = r.taskRow?.quota != null ? Number(r.taskRow.quota) : quotaOfAmount(amountOf(r.poll?.json));
  if (r.finalStatus !== 'SUCCESS') return finalQuota === 0 ? '失败退款' : '失败未退';
  return finalQuota === expectedFinalQuota(r.c, r) ? '符合' : '不符';
}

function summaryRow(r) {
  const submitted = Boolean(r.taskId);
  const pre = !submitted ? '未预扣' : (r.preQuota === r.c.expectQuota ? '符合' : '不符');
  const finalAmount = amountOf(r.poll?.json) || '-';
  const actual = actualCreditsFrom(r);
  const status = submitted ? (r.finalStatus || '未提交') : '提交失败';
  return `| ${r.c.n} | \`${r.c.model}\` | ${r.c.name} | ${status} | ${r.c.credits ?? '-'} | ${actual ?? '-'} | ${fmt(r.preQuota)} | ${fmt(r.c.expectQuota)} | ${pre} | ${finalAmount} | ${finalMarkOf(r)} |`;
}

function mergeSummary(submitted) {
  const indexPath = path.join(OUT_DIR, '_汇总.md');
  const fresh = submitted.map(summaryRow);
  const header = [
    '# TokenHub 3D 扣费测试汇总 v1.1.3',
    '',
    `执行时间：${now()}`,
    '',
    '预期金额按 [3D模型价格配置说明.md](../../../渠道模型价格配置说明/3D模型价格配置说明.md) 第四节、分组倍率 1。积分模型按预估积分预扣，成功后按上游实际积分多退少补。Rodin 按档位表达式按次预扣，成功后不重算。最终符合指成功任务的平台 Quota 与实际用量结算一致。',
    '',
    '| # | 模型 | 用例 | 状态 | 预估积分 | 实际积分 | 预扣 Quota | 预期预扣 | 预扣 | 最终 amount | 最终 |',
    '|---|---|---|---|---:|---:|---:|---:|---|---:|---|',
    ...fresh,
    '',
  ];
  if (!process.env.THREED_TEST_CASES || !fs.existsSync(indexPath)) {
    fs.writeFileSync(indexPath, header.join('\n'));
    return;
  }
  let text = fs.readFileSync(indexPath, 'utf8');
  for (const row of fresh) {
    const n = row.match(/^\| (\d+) \|/)[1];
    const lineRe = new RegExp(`^\\| ${n} \\|.*$`, 'm');
    if (lineRe.test(text)) text = text.replace(lineRe, row);
    else text += `${row}\n`;
  }
  text += `\n补跑时间：${now()}。用例 ${submitted.map((r) => r.c.n).join(', ')}。\n`;
  fs.writeFileSync(indexPath, text);
}

async function main() {
  fs.mkdirSync(OUT_DIR, { recursive: true });
  const probe = await request('GET', '/api/status');
  if (probe.status !== 200) {
    console.error(`本地网关未就绪 HTTP ${probe.status}`);
    process.exit(1);
  }
  const cases = selectedCases();
  console.log(`输出目录 ${OUT_DIR}`);
  console.log(`用例 ${cases.length}，提交每秒 ${SUBMIT_PER_SECOND} 条`);

  async function submitOne(c) {
    const payload = { model: c.model, ...c.body };
    const record = {
      c, startedAt: now(), submit: null, taskId: '', requestId: '',
      polls: 0, finalStatus: '', poll: null, logs: [],
      earlyAmount: '', earlyQuota: null, logQuota: null, preQuota: null, groupRatio: null,
      pollElapsedMs: 0, taskRow: null, upstream: null,
    };
    try {
      record.submit = await request('POST', '/v1/3d/generations', payload);
    } catch (err) {
      record.submit = { status: 0, json: { error: String(err) }, elapsedMs: 0, requestId: '' };
    }
    record.requestId = record.submit.requestId || '';
    record.taskId = taskIdOf(record.submit.json);
    console.log(`提交 ${c.n} ${c.model} ${c.name} HTTP ${record.submit.status} task=${record.taskId || '-'}`);
    writeCase(c, record);
    return record;
  }

  const submitted = [];
  for (const c of cases) {
    const record = await submitOne(c);
    if (record.taskId) {
      await pollOne(record);
      await attachLogs(record);
      record.taskRow = fetchTaskRow(record.taskId);
      record.upstream = record.taskRow?.upstream_response || record.taskRow?.data || null;
      writeCase(record.c, record);
      const mark = record.preQuota === record.c.expectQuota ? '预扣符合' : '预扣不符';
      const finalAmount = amountOf(record.poll?.json) || '-';
      console.log(`完成 ${record.c.n} ${record.finalStatus} ${mark} pre=${record.preQuota} expect=${record.c.expectQuota} amount=${finalAmount} actual=${actualCreditsFrom(record) ?? '-'}`);
    } else {
      await attachLogs(record);
      writeCase(record.c, record);
    }
    submitted.push(record);
    await sleep(1500);
  }

  mergeSummary(submitted);
  const preOk = submitted.filter((r) => r.preQuota === r.c.expectQuota).length;
  const finalOk = submitted.filter((r) => finalMarkOf(r) === '符合').length;
  console.log(`预扣符合 ${preOk}/${submitted.length}，最终符合 ${finalOk}/${submitted.length}`);
  console.log('全部用例已写完');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
