import moderationUsers from './moderationUsers'
import groupCacheTest from './groupCacheTest'
import requestCapture from './requestCapture'
import astraGateway from './astraGateway'
import overview from './overview'
import channels from './channels'
import accounts from './accounts'
import resources from './resources'
import ops from './ops'
import settings from './settings'
import audit from './audit'
import promptAudit from './promptAudit'
import promptRules from './promptRules'
import safetyPromptAudit from './safetyPromptAudit'
import plugins from './plugins'
import intelligentTests from './intelligentTests'
import accountHealth from './accountHealth'
import harvestFlow from './harvestFlow'

const messages = {
  ...moderationUsers,
  ...groupCacheTest,
  ...requestCapture,
  ...astraGateway,
  ...overview,
  ...channels,
  ...accounts,
  ...resources,
  ...ops,
  ...settings,
  ...audit,
  ...promptAudit,
  ...promptRules,
  ...safetyPromptAudit,
  ...plugins,
  ...intelligentTests,
  ...accountHealth,
  ...harvestFlow,
}

import siteTheme from '@/components/admin/theme/siteTheme.zh'
export default {...messages,settings:{...messages.settings,siteTheme}}
