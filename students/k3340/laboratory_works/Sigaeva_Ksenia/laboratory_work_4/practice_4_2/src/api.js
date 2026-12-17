import axios from 'axios'

const api = axios.create({ baseURL: 'http://127.0.0.1:8000' })

export const getWarriors = async () => {
  const response = await api.get('/warriors/list/')
  return response.data.results
}

export const createWarrior = (warrior) => api.post('/warrior/create1', warrior)
