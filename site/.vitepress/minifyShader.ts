// Shader text is imported from .glsl files and ships without its comments and spare space.

export function minifyShader(source: string) {
  const lines = source.replace(/\/\*[\s\S]*?\*\//g, ' ').replace(/\/\/[^\n]*/g, '')
    .split('\n').map(line => line.replace(/\s+/g, ' ').trim()).filter(Boolean)
  let out = '', code = ''
  for (const line of lines) {
    // a preprocessor line keeps its own line and its spaces: "#define A (x)" is not "#define A(x)"
    if (line.startsWith('#')) {
      out += (code ? tighten(code) + '\n' : '') + line + '\n'
      code = ''
    } else code += (code ? ' ' : '') + line
  }
  return out + tighten(code) + '\n'
}

// only spaces beside punctuation that can never join into another token
const tighten = (code: string) => code.replace(/ ?([{}()[\];,=]) ?/g, '$1')

export const shaderPlugin = {
  name: 'glade-shader',
  transform(code: string, id: string) {
    if (!id.endsWith('.glsl')) return
    return { code: `export default ${JSON.stringify(minifyShader(code))}`, map: null }
  }
}
