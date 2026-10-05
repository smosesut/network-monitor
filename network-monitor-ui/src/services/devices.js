import { mockDevices } from '../data/mockDevices.js'

export async function getDevices() {
  if (import.meta.env.VITE_DATA_SOURCE !== 'api') return mockDevices
  // Adjust URL and fields once the team's OpenAPI schema is agreed on.
  const response = await fetch('/api/devices')
  if (!response.ok) throw new Error(`Device request failed (${response.status}).`)
  const devices = await response.json()
  if (!Array.isArray(devices)) throw new Error('Expected an array from /api/devices.')
  return devices
}
