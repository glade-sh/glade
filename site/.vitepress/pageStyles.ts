// Keep server-rendered links and client-side navigation on the same page styles.
export function pageStyles(path: string) {
  const route = path.replace(/\.html$/, '')
  if (route === '/' || route === '/index') return ['/css/home-page.css']
  const styles = ['/css/documentation.css']
  if (['/guide/quickstart', '/guide/support-map', '/guide/workflows/ci'].includes(route)) {
    styles.push('/css/trace-guides.css')
  }
  return styles
}
