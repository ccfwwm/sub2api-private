const stages: Record<string,[string,string]> = {
  review: ['需要人工核对','Manual review'], undelivered: ['已核账，未交付','Settled, not delivered'],
  expired: ['成品已过期','Expired'], unavailable: ['成品不可用','Unavailable'], processing: ['正在交付','Delivering'],
  waiting_workers: ['等待调度','Queued'], waiting_submission: ['等待大请求提交名额','Waiting for submission slot'],
  waiting_cluster: ['等待共享提交资源','Waiting for shared capacity'], waiting_memory: ['等待提交内存','Waiting for memory'],
  waiting_account: ['等待账号容量','Waiting for account'], preparing: ['正在准备请求','Preparing'],
  request: ['正在请求上游','Contacting provider'], poll: ['正在查询结果','Polling'],
  recovery: ['恢复与查询','Recovery'], transfer: ['成品下载','Downloading'],
  image: ['正在校验图片','Validating image'], probe: ['正在探测音视频','Probing media'],
  pixels: ['图片解码','Decoding'], response: ['读取响应','Reading response'], submitted: ['提交阶段结束','Submission finished'],
  settling: ['正在结算','Settling'], interrupted: ['处理中断','Interrupted'],
  waiting_transfer: ['等待下载','Waiting for transfer'], waiting_image: ['等待图片校验','Waiting for image validation'],
  waiting_probe: ['等待音视频探测','Waiting for probe'], waiting_response: ['等待响应内存','Waiting for response memory'],
  waiting_pixels: ['等待解码内存','Waiting for decode memory']
}
export function mediaPhase(name: string | undefined, tr: (zh: string,en: string) => string) {
  const pair = name && stages[name]
  return pair ? tr(...pair) : ''
}
