// エディタのリンク入力（http／https／mailto のみ。F-11）の正規化。
import { isAllowedLink } from '../richtext'

/** ホスト名（`.` を含む名前・localhost・IPv4）に続く `:ポート`。`tel:0312345678` のような「スキーム:数字」は含めない。 */
const HOST_PORT = /^(?:localhost|[a-z0-9-]+(?:\.[a-z0-9-]+)+):(\d+)(?:[/?#]|$)/i

function parsable(url: string): string | undefined {
  return URL.canParse(url) ? url : undefined
}

/** スキーム付き入力の検証。http／https はホスト名が空・ドットだけでなく、mailto は `?` の前に宛先（`@` 以外）があること。 */
function validScheme(url: string): boolean {
  if (!URL.canParse(url)) return false
  const parsed = new URL(url)
  if (parsed.protocol === 'mailto:') return parsed.pathname.replace(/@/g, '') !== ''
  return /^https?:\/\/[^/?#]/i.test(url) && parsed.hostname.replace(/\./g, '') !== ''
}

/** リンク URL を http／https／mailto に限定する。スキームなしは https:// を補う。許可外・不正な URL は undefined。 */
export function normalizeLinkUrl(raw: string): string | undefined {
  const url = raw.trim()
  if (url === '' || /\s/.test(url)) return undefined
  const hostPort = HOST_PORT.exec(url)
  if (hostPort) {
    const port = Number(hostPort[1])
    if (port >= 1 && port <= 65535) return parsable(`https://${url}`)
  }
  if (/^[a-z][a-z0-9+.-]*:/i.test(url))
    return isAllowedLink(url) && validScheme(url) ? url : undefined
  if (/^[^/@\s]+@[^/@\s]+$/.test(url)) return `mailto:${url}`
  if (url.startsWith('//')) return undefined
  return parsable(`https://${url}`)
}
