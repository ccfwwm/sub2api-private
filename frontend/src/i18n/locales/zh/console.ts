import publicMessages from './public'
import userLoading from './userLoading'
import monitorPolicy from './monitorPolicy'
import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import overview from './admin/overview'
import resources from './admin/resources'

import probeConfig from './probeConfig'

export default {
  ...publicMessages,
  userLoading,
  monitorPolicy,
  probeConfig,
  adminAccessKeys,
  mcp,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  admin: { ...overview, ...resources },
}
