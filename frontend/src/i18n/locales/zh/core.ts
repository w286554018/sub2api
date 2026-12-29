import publicTransit from './publicTransit'
import common from './common'
import landing from './landing'
import misc from './misc'
import siwc from './siwc'

export default { ...common, ...landing, landing, ...publicTransit, ...misc, siwc }
