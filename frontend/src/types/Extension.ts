// A page shown in place of the editor for every file with one of its extensions.
export interface ExtensionFileHandler {
  extensions: string[] // Lower case, with no dot.
  entry: string // From the extension's folder.
}

export interface Extension {
  name: string
  files: ExtensionFileHandler[]
  settings: { id: string; default: unknown }[]
}

// A kind of file an extension opens, offered when a file is made.
export interface NewFileType {
  extension: string
  label: string
}
