// Only carry the local studio handoff through registration. The launch view
// validates the application, origin, callback and state before authorizing.
export function studioRedirect(value: unknown): string | undefined {
  return typeof value === 'string' && value.startsWith('/creative-studio?') ? value : undefined
}

export function studioAuthLink(path: '/login' | '/register', value: unknown) {
  const redirect = studioRedirect(value)
  return redirect ? { path, query: { redirect } } : path
}
