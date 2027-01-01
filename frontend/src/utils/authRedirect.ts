// Login can resume any local protected route, including a studio callback query.
export function loginRedirect(value: unknown): string {
  if (typeof value !== 'string' || !value.startsWith('/') || value.startsWith('//') ||
      /[\\\r\n\t]/.test(value)) return '/dashboard'
  return value
}

// Only explicit local destinations survive the switch between sign-in and signup.
// Studio validates its own callback, origin and state in the launch view.
export function registrationRedirect(value: unknown): string | undefined {
  if (value === '/keys') return value
  const path = loginRedirect(value)
  return path.startsWith('/creative-studio?') ? path : undefined
}

export function registrationLink(path: '/login' | '/register', value: unknown) {
  const redirect = registrationRedirect(value)
  return redirect ? { path, query: { redirect } } : path
}
