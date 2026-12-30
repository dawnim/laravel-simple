// 用完整请求判断是否为同一次重试。提交成功后才清空请求号。
export function createSubmission() {
  let signature = ''
  let id = ''
  function request(data: object) {
    const next = JSON.stringify(data)
    if (next !== signature) {
      signature = next
      id =
        globalThis.crypto?.randomUUID?.() ??
        Date.now().toString(36) + Math.random().toString(36).slice(2)
    }
    return id
  }
  request.reset = () => {
    signature = ''
  }
  return request
}
