import { reactive } from 'vue'

const baseURL = (import.meta.env.VITE_API_URL || 'http://127.0.0.1:8080').replace(
  /\/$/,
  '',
)

export const auth = reactive({
  token: sessionStorage.getItem('newspaper_token') || '',
  user: null,
})

export async function request(path, options = {}) {
  const headers = { ...options.headers }
  if (auth.token) headers.Authorization = `Bearer ${auth.token}`
  if (options.body !== undefined) headers['Content-Type'] = 'application/json'
  let response
  try {
    response = await fetch(`${baseURL}${path}`, {
      ...options,
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    })
  } catch {
    throw new Error('Нет соединения с сервером ЛР3. Проверьте, что Go API запущен.')
  }
  const result =
    response.status === 204 ? null : await response.json().catch(() => null)
  if (!response.ok) {
    if (response.status === 401 && auth.token) {
      auth.token = ''
      auth.user = null
      sessionStorage.removeItem('newspaper_token')
    }
    const message = result?.error || `Ошибка сервера: ${response.status}`
    throw new Error(message)
  }
  return result
}

export function setToken(token) {
  auth.token = token
  sessionStorage.setItem('newspaper_token', token)
}

export function clearToken() {
  auth.token = ''
  auth.user = null
  sessionStorage.removeItem('newspaper_token')
}

export async function loadUser() {
  if (!auth.token) return null
  auth.user = await request('/api/auth/me')
  return auth.user
}

export function list(resource, page = 1) {
  return request(`/api/${resource}?page=${page}`)
}

export async function all(resource) {
  const items = []
  for (let page = 1; page <= 100; page++) {
    const result = await list(resource, page)
    items.push(...result.items)
    if (result.items.length < 20) break
  }
  return items
}

export function create(resource, body) {
  return request(`/api/${resource}`, { method: 'POST', body })
}

export function update(resource, id, body) {
  return request(`/api/${resource}/${id}`, { method: 'PATCH', body })
}

export function formatDate(value) {
  return value ? new Date(value).toLocaleDateString('ru-RU') : '—'
}

export function formatMoney(value) {
  return new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB' }).format(
    Number(value || 0),
  )
}

export function apiError(error) {
  const messages = {
    'invalid credentials': 'Неверный логин или пароль',
    'username is unavailable': 'Этот логин уже занят',
    unauthorized: 'Войдите снова',
    'operator role required': 'Это действие доступно оператору',
    'invalid or conflicting data':
      'Проверьте данные: запись уже существует или нарушает ограничение',
    'record has dependencies':
      'Запись связана с другими данными и не может быть удалена',
    'quantity exceeds print run or demand':
      'Количество превышает остаток тиража или потребности',
    'allocation already dispatched':
      'Экземпляры по этому направлению уже отправлены. Выберите другой тираж.',
    'invalid print run or demand':
      'Тираж и потребность должны относиться к одному выпуску',
    'complete pending deliveries first':
      'Сначала отправьте назначенные экземпляры напечатанных тиражей',
    'current password is incorrect': 'Неверный текущий пароль',
  }
  return messages[error?.message] || error?.message || 'Не удалось выполнить действие'
}
