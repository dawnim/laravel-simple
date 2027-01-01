import { App } from '@capacitor/app'
import { AndroidBiometryStrength, BiometricAuth } from '@aparajita/capacitor-biometric-auth'
import { notice } from '../resources/js/forum'
import { t } from '../resources/js/i18n'

const key = 'bbs.privacy'
const mask = document.querySelector<HTMLDialogElement>('#privacy')!
const unlock = mask.querySelector('button')!
mask.oncancel = (event) => event.preventDefault()

async function verify() {
  unlock.disabled = true
  try {
    await BiometricAuth.authenticate({
      reason: t('验证身份以解锁青屿'),
      androidTitle: t('应用锁'),
      androidBiometryStrength: AndroidBiometryStrength.strong,
      allowDeviceCredential: true,
      cancelTitle: t('取消')
    })
    return true
  } catch {
    return false
  } finally {
    unlock.disabled = false
  }
}

export const privacy = {
  get privacyLock() {
    return localStorage.getItem(key) === '1'
  },
  async setPrivacyLock(enabled: boolean) {
    if (!(await BiometricAuth.checkBiometry()).deviceIsSecure) {
      notice(t('请先在系统设置中启用锁屏密码'))
      return false
    }
    if (!(await verify())) return false
    if (enabled) localStorage.setItem(key, '1')
    else localStorage.removeItem(key)
    return true
  }
}

export function protect() {
  unlock.onclick = async () => {
    if (await verify()) mask.close()
  }
  function lock() {
    unlock.textContent = t('解锁青屿')
    mask.showModal()
  }
  // Android 的系统验证框也会触发 resume。每次真正切后台只自动唤起一次。
  let resume = false
  App.addListener('appStateChange', ({ isActive }) => {
    if (!privacy.privacyLock || unlock.disabled) return
    if (!isActive) {
      lock()
      resume = true
    } else if (resume) {
      resume = false
      unlock.click()
    }
  })
  if (privacy.privacyLock) {
    lock()
    unlock.click()
  }
}
