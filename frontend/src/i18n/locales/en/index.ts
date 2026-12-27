// Complete catalogue for tooling and explicitly requested full loads.
import consoleMessages from './console'
import billing from './billing'
import traffic from './traffic'
import connections from './connections'
import securityRecords from './securityRecords'
import siwc from './siwc'
import autoConfig from './autoConfig'
import priorityScheduling from './priorityScheduling'
import requestTiming from './requestTiming'
import latencyObservability from './latencyObservability'
import qualityOps from './qualityOps'
import controlledExperiments from './controlledExperiments'
import accountOps from './accountOps'
import aiOps from './aiOps'
import aiOpsControl from './aiOpsControl'
import tokenGuard from './tokenGuard'
import pelicanTests from './pelicanTests'
import modelTrace from './modelTrace'
import tokenGuardV2 from './tokenGuardV2'
import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import channelMonitorV3 from './channelMonitorV3'
import supportTickets from './supportTickets'
import batchImage from './batchImage'
import misc from './misc'
import admin from './admin'
import supplier from './supplier'
export default {
  ...consoleMessages,
  traffic,
  connections,
  securityRecords,
  siwc,
  autoConfig,
  priorityScheduling,
  latencyObservability,
  qualityOps,
  controlledExperiments,
  accountOps,
  aiOps,
  aiOpsControl,
  tokenGuard,
  pelicanTests,
  modelTrace,
  tokenGuardV2,
  adminAccessKeys,
  mcp,
  landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...channelMonitorV3,
  ...supportTickets,
  ...batchImage,
  ...misc,
  billing,
  requestTiming,
  admin,
  ...supplier,
}
