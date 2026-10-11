// Code colours from the goiridium.dev editor (iridium-site site.css:
// --kw --fn --str --ty --co). Used for both themes: code stays dark, like the site.
export const forge = {
  name: 'iridium-forge',
  type: 'dark' as const,
  colors: {
    'editor.background': '#0d0f12',
    'editor.foreground': '#e3e6ea',
  },
  tokenColors: [
    { scope: ['comment', 'punctuation.definition.comment'], settings: { foreground: '#6d737e', fontStyle: 'italic' } },
    {
      scope: [
        'keyword', 'keyword.control', 'keyword.function', 'keyword.type', 'keyword.var', 'keyword.const',
        'keyword.package', 'keyword.import', 'keyword.struct', 'keyword.interface', 'keyword.map',
        'storage.modifier', 'storage.type.function', 'storage.type.class',
      ],
      settings: { foreground: '#c792ea' },
    },
    { scope: ['keyword.operator'], settings: { foreground: '#a3a8b1' } },
    { scope: ['entity.name.function', 'support.function', 'variable.function', 'entity.name.tag'], settings: { foreground: '#82aaff' } },
    { scope: ['string', 'punctuation.definition.string'], settings: { foreground: '#ecc48d' } },
    {
      scope: ['entity.name.type', 'support.type', 'storage.type', 'entity.name.class', 'entity.other.attribute-name'],
      settings: { foreground: '#7fdbca' },
    },
    { scope: ['constant', 'constant.numeric', 'constant.language', 'support.constant', 'variable.other.constant'], settings: { foreground: '#f78c6c' } },
    { scope: ['variable', 'variable.other', 'entity.name.package', 'entity.name.import'], settings: { foreground: '#e3e6ea' } },
  ],
}
