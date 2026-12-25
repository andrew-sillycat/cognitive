#!/usr/bin/env node
/**
 * Mode-B Provisioner: Mounts Cognitive's governed OSDK + OAG MCP Gateway and compiled
 * Ontology Skill Packs (`SKILL.md`) into DeepSeek Harness (`@deepseek-ai/dsh`).
 *
 * - Authorizes published `guarantee_review@1.1.0` on `APP_CREDIT_DD_OSDK` if not yet pinned.
 * - Issues a least-privilege OSDK MCP credential (`mcp:connect`, `objects:read`, `evidence:read`,
 *   `queries:execute`, `rules:evaluate`, `actions:validate` — zero `actions:execute` auto-write).
 * - Exports compiled `SKILL.md` bundles into `<repo>/.dsh/skills/` (project rank 100) and, when
 *   `--install-desktop` is set, `~/.dsh/skills/` (user rank 400).
 * - When `--install-desktop` is set, idempotently updates ONLY the `cognitive_credit_dd` entry
 *   under `- id: mcp-manager` in `~/.dsh/profiles/desktop/cordis.patch.yml` (preserving all other
 *   rows byte-for-byte and never printing existing secrets).
 * - Verifies live MCP Streamable-HTTP handshake, `GET -> 405` negotiation, `tools/list`, and
 *   live OAG provenance `tools/call` (`oag_evidence_explain`).
 */
import { copyFile, mkdir, readFile, stat, writeFile } from 'node:fs/promises'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(__dirname, '..', '..')
const origin = (process.env.COGNITIVE_ORIGIN || 'http://127.0.0.1:5493').replace(/\/$/, '')
const appId = process.env.COGNITIVE_OSDK_APP_ID || 'APP_CREDIT_DD_OSDK'
const serverName = process.env.COGNITIVE_DSH_SERVER_NAME || 'cognitive_credit_dd'
const args = new Set(process.argv.slice(2))
const installDesktop = args.has('--install-desktop')
const quiet = args.has('--quiet')

const BEGIN_MARKER = '# --- BEGIN COGNITIVE OSDK MCP (managed by sync-dsh-desktop.mjs) ---'
const END_MARKER = '# --- END COGNITIVE OSDK MCP ---'

async function fetchJson(urlPath, init = {}) {
  const res = await fetch(`${origin}${urlPath}`, {
    ...init,
    headers: {
      Accept: 'application/json',
      ...(init.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init.headers || {}),
    },
  })
  const text = await res.text()
  let data = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = { raw: text }
    }
  }
  if (!res.ok) {
    throw new Error(`${init.method || 'GET'} ${urlPath} failed (${res.status}): ${text.slice(0, 300)}`)
  }
  return data
}

async function ensureGuaranteeReviewBound() {
  const app = await fetchJson(`/api/cognitive/osdk/apps/${encodeURIComponent(appId)}`)
  const alreadyPinned = (app.scopedFunctions || []).some(f => f.id === 'guarantee_review')
  if (alreadyPinned && app.mcpEnabled === true) {
    return app
  }
  const fnCatalog = await fetchJson('/api/cognitive/functions')
  const fnItems = Array.isArray(fnCatalog?.items) ? fnCatalog.items : Array.isArray(fnCatalog) ? fnCatalog : []
  const pubGr = fnItems.find(
    f => f?.spec?.id === 'guarantee_review' && f?.spec?.status === 'published' && f?.spec?.version === '1.1.0',
  ) || fnItems.find(f => f?.spec?.id === 'guarantee_review' && f?.spec?.status === 'published')

  if (!pubGr) {
    return app
  }
  const nextFunctions = [...(app.scopedFunctions || [])]
  if (!alreadyPinned) {
    nextFunctions.push({
      id: pubGr.spec.id,
      version: pubGr.spec.version,
      revision: pubGr.revision,
    })
  }
  const nextLinks = new Set(app.scopedLinkTypes || [])
  for (const rs of pubGr.spec.allowed_reads || []) {
    for (const lk of rs.links || []) {
      nextLinks.add(lk === 'external_guarantee' && nextLinks.has('guarantee') ? 'guarantee' : lk)
    }
  }
  const payload = {
    appId: app.appId,
    name: app.name,
    packageName: app.packageName,
    description: app.description || '',
    ontologyDomain: app.ontologyDomain,
    scopedObjectTypes: app.scopedObjectTypes || [],
    scopedLinkTypes: [...nextLinks],
    scopedInterfaces: app.scopedInterfaces || [],
    scopedActionTypes: app.scopedActionTypes || [],
    scopedFunctions: nextFunctions,
    scopedRules: app.scopedRules || [],
    mcpEnabled: true,
    executionPolicy: app.executionPolicy,
    revision: app.revision,
    status: app.status,
  }
  return fetchJson(`/api/cognitive/osdk/apps/${encodeURIComponent(appId)}`, {
    method: 'PUT',
    body: JSON.stringify(payload),
  })
}

async function issueScopedMcpCredential() {
  const res = await fetchJson(`/api/cognitive/osdk/apps/${encodeURIComponent(appId)}/credentials`, {
    method: 'POST',
    body: JSON.stringify({
      name: 'DeepSeek Harness Desktop (OSDK + OAG Mode-B)',
      expiresInHours: 168,
      permissions: [
        'mcp:connect',
        'objects:read',
        'evidence:read',
        'queries:execute',
        'rules:evaluate',
        'actions:validate',
      ],
    }),
  })
  if (!res?.token || typeof res.token !== 'string') {
    throw new Error('OSDK credential endpoint did not return a bearer token')
  }
  return res.token
}

async function exportCompiledSkills(mcpUrl) {
  const listRes = await fetchJson('/api/cognitive/skills')
  const items = Array.isArray(listRes?.items) ? listRes.items : []
  const projectSkillsRoot = path.join(repoRoot, '.dsh', 'skills')
  const userSkillsRoot = path.join(os.homedir(), '.dsh', 'skills')
  await mkdir(projectSkillsRoot, { recursive: true })
  if (installDesktop) {
    await mkdir(userSkillsRoot, { recursive: true })
  }

  const exported = []
  for (const sk of items) {
    if (!sk?.id) continue
    const ver = sk.version || '1.0.0'
    const q = new URLSearchParams({
      version: ver,
      app_id: appId,
      mcp_url: mcpUrl,
    })
    const bundle = await fetchJson(`/api/cognitive/skills/${encodeURIComponent(sk.id)}/dsh-bundle?${q}`)
    if (!bundle?.dsh_skill_name || !bundle?.skill_md) continue

    const projDir = path.join(projectSkillsRoot, bundle.dsh_skill_name)
    await mkdir(projDir, { recursive: true })
    await writeFile(path.join(projDir, 'SKILL.md'), bundle.skill_md, 'utf8')
    await writeFile(path.join(projDir, 'manifest.json'), bundle.manifest_json || '{}', 'utf8')

    if (installDesktop) {
      const usrDir = path.join(userSkillsRoot, bundle.dsh_skill_name)
      await mkdir(usrDir, { recursive: true })
      await writeFile(path.join(usrDir, 'SKILL.md'), bundle.skill_md, 'utf8')
    }

    exported.push({
      skillId: sk.id,
      dshSkillName: bundle.dsh_skill_name,
      digest: bundle.bundle_digest,
    })
  }
  return exported
}

function buildManagedMcpBlock(mcpUrl, token) {
  return [
    BEGIN_MARKER,
    '- id: mcp-manager',
    '  name: "@deepseek-ai/dsh-mcp-manager"',
    '  config:',
    '    servers:',
    `      ${serverName}:`,
    '        transport: streamable-http',
    `        url: ${mcpUrl}`,
    '        headers:',
    `          Authorization: "Bearer ${token}"`,
    '        enabled: true',
    '        toolLoading: eager',
    END_MARKER,
  ].join('\n')
}

async function patchDesktopProfile(mcpUrl, token) {
  const desktopProfileDir = path.join(os.homedir(), '.dsh', 'profiles', 'desktop')
  const patchPath = path.join(desktopProfileDir, 'cordis.patch.yml')
  try {
    await stat(patchPath)
  } catch {
    return { updated: false, reason: 'desktop profile cordis.patch.yml not present' }
  }

  const backupPath = path.join(desktopProfileDir, 'cordis.patch.yml.bak-cognitive-mode-b')
  try {
    await stat(backupPath)
  } catch {
    await copyFile(patchPath, backupPath)
  }

  const current = await readFile(patchPath, 'utf8')
  const block = buildManagedMcpBlock(mcpUrl, token)

  let next
  const beginIdx = current.indexOf(BEGIN_MARKER)
  const endIdx = current.indexOf(END_MARKER)
  if (beginIdx !== -1 && endIdx !== -1 && endIdx > beginIdx) {
    const afterEnd = endIdx + END_MARKER.length
    next = current.slice(0, beginIdx).replace(/\s*$/, '') + '\n' + block + '\n' + current.slice(afterEnd).replace(/^\n+/, '')
  } else if (/^- id:\s*mcp-manager\b/m.test(current)) {
    // User already has a custom mcp-manager section; insert as an isolated server row instead so we never clobber other servers!
    const rowBlock = [
      BEGIN_MARKER,
      '- insert:',
      `    - id: mcp-server-${serverName.replace(/_/g, '-')}`,
      '      name: "@deepseek-ai/dsh-mcp-manager/server"',
      '      config:',
      `        serverName: ${serverName}`,
      '        transport: streamable-http',
      `        url: ${mcpUrl}`,
      '        headers:',
      `          Authorization: "Bearer ${token}"`,
      '        toolLoading: eager',
      END_MARKER,
    ].join('\n')
    next = current.replace(/\s*$/, '') + '\n' + rowBlock + '\n'
  } else {
    next = current.replace(/\s*$/, '') + '\n' + block + '\n'
  }

  await writeFile(patchPath, next, { encoding: 'utf8', mode: 0o600 })
  return { updated: true, patchPath, backupPath }
}

async function verifyLiveMcpEndpoint(mcpUrl, token) {
  const headers = {
    'Content-Type': 'application/json',
    Accept: 'application/json, text/event-stream',
    Authorization: `Bearer ${token}`,
  }
  const initResp = await fetch(mcpUrl, {
    method: 'POST',
    headers,
    body: JSON.stringify({
      jsonrpc: '2.0',
      id: 1,
      method: 'initialize',
      params: {
        protocolVersion: '2025-03-26',
        capabilities: {},
        clientInfo: { name: 'dsh-desktop-mode-b-probe', version: '0.2.3' },
      },
    }),
  })
  if (!initResp.ok) {
    throw new Error(`MCP initialize HTTP ${initResp.status}`)
  }
  const initJson = await initResp.json()

  const notifResp = await fetch(mcpUrl, {
    method: 'POST',
    headers,
    body: JSON.stringify({ jsonrpc: '2.0', method: 'notifications/initialized' }),
  })
  if (notifResp.status !== 202) {
    throw new Error(`Expected 202 Accepted on notifications/initialized, got ${notifResp.status}`)
  }

  const getResp = await fetch(mcpUrl, {
    method: 'GET',
    headers: { Accept: 'text/event-stream', Authorization: `Bearer ${token}` },
  })
  if (getResp.status !== 405) {
    throw new Error(`Expected 405 Method Not Allowed on stateless GET SSE probe, got ${getResp.status}`)
  }

  const listResp = await fetch(mcpUrl, {
    method: 'POST',
    headers,
    body: JSON.stringify({ jsonrpc: '2.0', id: 2, method: 'tools/list', params: {} }),
  })
  const listJson = await listResp.json()
  const toolNames = (listJson?.result?.tools || []).map(t => t.name)

  const evResp = await fetch(mcpUrl, {
    method: 'POST',
    headers,
    body: JSON.stringify({
      jsonrpc: '2.0',
      id: 3,
      method: 'tools/call',
      params: {
        name: 'oag_evidence_explain',
        arguments: {
          object_ids: ['ORG-A'],
          relation_types: ['actual_control', 'guarantee'],
          direction: 'both',
        },
      },
    }),
  })
  const evJson = await evResp.json()
  const evText = evJson?.result?.content?.[0]?.text || ''
  if (evJson?.result?.isError || !evText.includes('M24-CTRL-PER-A-ORG-A')) {
    throw new Error(`Live OAG evidence probe unexpected response: ${evText.slice(0, 300)}`)
  }

  return {
    protocolVersion: initJson?.result?.protocolVersion,
    toolCount: toolNames.length,
    oagTools: toolNames.filter(n => n.startsWith('oag_')),
    functionTools: toolNames.filter(n => n.startsWith('query_')),
  }
}

async function main() {
  const mcpUrl = `${origin}/api/osdk/v2/apps/${encodeURIComponent(appId)}/mcp`
  await ensureGuaranteeReviewBound()
  const token = await issueScopedMcpCredential()
  const skills = await exportCompiledSkills(mcpUrl)

  const localSnippetPath = path.join(repoRoot, '.dsh', 'cordis.cognitive.patch.yml')
  await writeFile(localSnippetPath, buildManagedMcpBlock(mcpUrl, token) + '\n', {
    encoding: 'utf8',
    mode: 0o600,
  })

  let desktopResult = { updated: false }
  if (installDesktop) {
    desktopResult = await patchDesktopProfile(mcpUrl, token)
  }

  const probe = await verifyLiveMcpEndpoint(mcpUrl, token)

  if (!quiet) {
    const maskedToken = `${token.slice(0, 14)}...${token.slice(-6)}`
    console.log(JSON.stringify({
      ok: true,
      mode: 'B (OSDK + OAG MCP + Compiled SKILL.md)',
      mcpServerName: serverName,
      mcpUrl,
      issuedTokenMasked: maskedToken,
      protocolVersion: probe.protocolVersion,
      exposedToolCount: probe.toolCount,
      oagTools: probe.oagTools,
      functionTools: probe.functionTools,
      exportedSkills: skills,
      projectSkillsDir: path.join(repoRoot, '.dsh', 'skills'),
      desktopProfileUpdated: desktopResult.updated,
      ...(desktopResult.patchPath ? { desktopPatchPath: desktopResult.patchPath } : {}),
    }, null, 2))
  }
}

main().catch(err => {
  console.error('[sync-dsh-desktop] failed:', err instanceof Error ? err.message : err)
  process.exit(1)
})
