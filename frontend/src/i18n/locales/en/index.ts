// Complete catalogue for tooling and explicitly requested full loads.
import consoleMessages from './console'
import billing from './billing'
import traffic from './traffic'
import tokenGuard from './tokenGuard'
import requestTiming from './requestTiming'
import admin from './admin'

export default {
  ...consoleMessages,
  billing,
  traffic,
  tokenGuard,
  requestTiming,
  admin,
}
