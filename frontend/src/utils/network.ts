/** Connection information is optional (not available in Safari or Firefox). */
export function limitedConnection(allow3g = false): boolean {
  const connection = (navigator as Navigator & {
    connection?: { saveData?: boolean; effectiveType?: string; rtt?: number }
  }).connection
  return navigator.onLine === false || !!connection?.saveData ||
    ['slow-2g', '2g'].includes(connection?.effectiveType ?? '') ||
    (!allow3g && connection?.effectiveType === '3g') ||
    (connection?.rtt ?? 0) >= 400
}
