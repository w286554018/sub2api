import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'
import zhCommon from '@/i18n/locales/zh/common'
import zhIntelligentTests from '@/i18n/locales/zh/admin/intelligentTests'
import zhAccountHealth from '@/i18n/locales/zh/admin/accountHealth'
import { SMART_OPS_MENU_ITEMS } from '@/constants/smartOpsMenu'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../AppSidebar.vue')
const componentSource = readFileSync(componentPath, 'utf8')
const stylePath = resolve(dirname(fileURLToPath(import.meta.url)), '../../../style.css')
const styleSource = readFileSync(stylePath, 'utf8')

describe('AppSidebar navigation copy', () => {
  it('uses the concise prompt rules label', () => {
    expect(zhCommon.nav.promptRules).toBe('提示词')
  })

  it('links administrators to the intelligent test center', () => {
    expect(zhIntelligentTests.intelligentTests.nav).toBe('智能测试')
    expect(componentSource).toContain("path: '/admin/intelligent-tests'")
    expect(componentSource).toContain("label: t('admin.intelligentTests.nav')")
  })

  it('links all administrators to account health', () => {
    expect(zhAccountHealth.accountHealth.nav).toBe('账号健康')
    expect(componentSource).toContain("path: '/admin/account-health'")
    expect(componentSource).toContain("label: t('admin.accountHealth.nav')")
    const line = componentSource.split('\n').find(sourceLine => sourceLine.includes("path: '/admin/account-health'")) ?? ''
    expect(line).not.toContain('superAdminOnly')
  })
})

describe('AppSidebar super administrator visibility', () => {
  it('marks plugin management as super-admin-only', () => {
    expect(componentSource).toContain("path: '/admin/plugins'")
    expect(componentSource).toContain('superAdminOnly: true')
  })

  it('only appends system settings for super administrators', () => {
    expect(componentSource).toContain('if (authStore.isSuperAdmin)')
    expect(componentSource).toContain("path: '/admin/settings'")
  })
})

describe('AppSidebar custom SVG styles', () => {
  it('does not override uploaded SVG fill or stroke colors', () => {
    expect(componentSource).toContain('.sidebar-svg-icon {')
    expect(componentSource).toContain('color: currentColor;')
    expect(componentSource).toContain('display: block;')
    expect(componentSource).not.toContain('stroke: currentColor;')
    expect(componentSource).not.toContain('fill: none;')
  })
})

describe('AppSidebar scroll position persistence', () => {
  it('binds a template ref to the sidebar nav element', () => {
    expect(componentSource).toContain('ref="sidebarNavRef"')
    expect(componentSource).toContain('sidebar-nav')
  })

  it('declares sidebarNavRef in script setup', () => {
    expect(componentSource).toContain("const sidebarNavRef = ref<HTMLElement | null>(null)")
  })

  it('saves scroll position on beforeUnmount', () => {
    expect(componentSource).toContain('onBeforeUnmount')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('sidebarNavRef.value.scrollTop')
  })

  it('restores scroll position on mount', () => {
    expect(componentSource).toContain('onMounted')
    expect(componentSource).toContain('appStore.sidebarScrollTop')
    expect(componentSource).toContain('nextTick')
  })
})

describe('AppSidebar collapsible groups', () => {
  it('lets the user collapse a group even while a child route is active', () => {
    // The expand state must come from the user's override first, falling back
    // to the active-route heuristic only when the user has not clicked yet.
    expect(componentSource).toContain('const groupExpandOverrides = ref<Map<string, boolean>>(new Map())')
    expect(componentSource).not.toContain('expandedGroups.value.has(item.path) || isGroupActive(item)')
  })
})

describe('AppSidebar header styles', () => {
  it('does not clip the version badge dropdown', () => {
    const sidebarHeaderBlockMatch = styleSource.match(/\.sidebar-header\s*\{[\s\S]*?\n {2}\}/)
    const sidebarBrandBlockMatch = componentSource.match(/\.sidebar-brand\s*\{[\s\S]*?\n\}/)

    expect(sidebarHeaderBlockMatch).not.toBeNull()
    expect(sidebarBrandBlockMatch).not.toBeNull()
    expect(sidebarHeaderBlockMatch?.[0]).not.toContain('@apply overflow-hidden;')
    expect(sidebarBrandBlockMatch?.[0]).not.toContain('overflow: hidden;')
  })
})

describe('AppSidebar subscription feature flag', () => {
  it('shows card top-ups only when public settings explicitly enable Catfk', () => {
    expect(componentSource).toMatch(/path: '\/catfk'[^\n]*featureFlag: \(\) => appStore\.cachedPublicSettings\?\.catfk_enabled === true/)
  })

  it('gates the My Subscriptions entry behind the subscription public-settings flag', () => {
    expect(componentSource).toContain('const flagSubscription = makeSidebarFlag(FeatureFlags.subscription)')
    expect(componentSource).toMatch(/path: '\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it('also hides the admin Subscription Management entry on recharge-only sites', () => {
    expect(componentSource).toMatch(/path: '\/admin\/subscriptions'[^\n]*featureFlag: flagSubscription/)
  })

  it('derives the purchase entry label from the site billing mode', () => {
    expect(componentSource).toContain("import { resolveSiteBillingMode } from '@/utils/siteBillingMode'")
    expect(componentSource).toMatch(/case 'recharge_only':\s*return t\('nav\.recharge'\)/)
    expect(componentSource).toMatch(/case 'subscription_only':\s*return t\('nav\.subscribe'\)/)
    expect(componentSource).toMatch(/path: '\/purchase'[^\n]*label: purchaseNavLabel\.value/)
  })
})

describe('AppSidebar smart operations group', () => {
  const smartOpsBlock = componentSource.match(/path: '\/admin\/smart-ops'[\s\S]*?\n {4}\] \},/)?.[0] ?? ''
  const pathsIn = (source: string) => [...source.matchAll(/path: '([^']+)'/g)].map(match => match[1])

  it('keeps request capture, Harvest, and both Token Guard versions together', () => {
    expect(smartOpsBlock).not.toBe('')
    expect(smartOpsBlock).toMatch(/path: '\/admin\/request-captures'[^\n]*featureFlag: \(\) => adminSettingsStore\.requestCaptureEnabled/)
    for (const path of ['/admin/request-captures', '/admin/harvest-flow', '/admin/token-guard', '/admin/token-guard-v2']) {
      expect(pathsIn(smartOpsBlock)).toContain(path)
      expect(pathsIn(componentSource).filter(item => item === path)).toHaveLength(1)
    }
  })

  it('keeps the group in the same order as the 智能运维 tab bar', () => {
    const navSource = readFileSync(resolve(dirname(componentPath), '../admin/operations/SmartOpsNav.vue'), 'utf8')
    expect(pathsIn(smartOpsBlock).slice(1)).toEqual(pathsIn(navSource))
    expect(pathsIn(smartOpsBlock).slice(1)).toEqual(SMART_OPS_MENU_ITEMS.map(item => item.path))
  })
})

describe('AppSidebar support tickets', () => {
  it('gates both entries behind the opt-in switch and keeps admins on their own page', () => {
    expect(componentSource).toContain('const flagSupportTickets = makeSidebarFlag(FeatureFlags.supportTickets)')
    expect(componentSource).toContain('const flagUserSupportTickets = () => flagSupportTickets() && !authStore.isAdmin')
    expect(componentSource).toMatch(/path: '\/support-tickets'[^\n]*featureFlag: flagUserSupportTickets[^\n]*badge: \(\) => supportTicketStore\.userUnread/)
    expect(componentSource).toMatch(/path: '\/admin\/support-tickets'[^\n]*featureFlag: flagSupportTickets[^\n]*badge: \(\) => supportTicketStore\.adminPending/)
  })

  it('renders badges for every item list and caps the number', () => {
    expect(componentSource.match(/data-testid="sidebar-nav-badge"/g)).toHaveLength(4)
    expect(componentSource).toContain("return count > 99 ? '99+' : String(count)")
    expect(componentSource).toContain('.sidebar-nav-badge-collapsed {')
  })
})

describe('AppSidebar MCP entry', () => {
  it('uses the MCP logo and shows the entry only when the deployment enables MCP', () => {
    expect(componentSource).toContain("render: () => h(Icon, { name: 'mcp' })")
    expect(componentSource).toContain('const flagMCP = makeSidebarFlag(FeatureFlags.mcp)')
    expect(componentSource).toMatch(/path: '\/settings\/mcp'[^\n]*icon: MCPIcon, featureFlag: flagMCP/)
    expect(componentSource).toMatch(/if \(flagMCP\(\)\) filtered\.push\(\{ path: '\/settings\/mcp'[^\n]*icon: MCPIcon/)
    expect(componentSource).not.toMatch(/path: '\/settings\/mcp'[^\n]*PluginIcon/)
  })
})

describe('AppSidebar new feature notices', () => {
  it('shows the shared dismissible notice beside the admin settings entry', () => {
    expect(componentSource).toContain("import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'")
    expect(componentSource).toContain("NEW_FEATURE_NOTICES.protocolFeatureSwitches")
    expect(componentSource).toContain("item.path === '/admin/settings'")
    expect(componentSource).toContain('<NewFeatureBadge')
  })
})

describe('AppSidebar MCP entry', () => {
  it('uses the MCP logo and shows the entry only when the deployment enables MCP', () => {
    expect(componentSource).toContain("render: () => h(Icon, { name: 'mcp' })")
    expect(componentSource).toContain('const flagMCP = makeSidebarFlag(FeatureFlags.mcp)')
    expect(componentSource).toMatch(/path: '\/settings\/mcp'[^\n]*icon: MCPIcon, featureFlag: flagMCP/)
    expect(componentSource).toMatch(/if \(flagMCP\(\)\) filtered\.push\(\{ path: '\/settings\/mcp'[^\n]*icon: MCPIcon/)
    expect(componentSource).not.toMatch(/path: '\/settings\/mcp'[^\n]*PluginIcon/)
  })
})
