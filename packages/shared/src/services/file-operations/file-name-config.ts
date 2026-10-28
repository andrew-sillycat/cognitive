export interface FileNameFieldConfig {
  nameField: string
  fallbackField?: string
  useDynamicType?: boolean
}

export const fileNameFieldConfigs: Record<string, FileNameFieldConfig> = {
  'out-canvas-text': {
    nameField: '{type}.content_index',
    useDynamicType: true
  },
  'out-canvas-ppt': {
    nameField: '{type}.content_index',
    useDynamicType: true
  },
  'out-canvas-html': {
    nameField: '{type}.content_index',
    useDynamicType: true
  },
  'out-iframe': {
    nameField: '{type}.0.title',
    fallbackField: '{type}.0.document.id',
    useDynamicType: true
  },
  'out-tiptap': {
    nameField: '{type}.title',
    fallbackField: '{type}.id',
    useDynamicType: true
  },
  'out-doc-editor': {
    nameField: '{type}.title',
    fallbackField: '{type}.id',
    useDynamicType: true
  },
  'out-docs': {
    nameField: '{type}.title',
    fallbackField: '{type}.id',
    useDynamicType: true
  },
  'out-canvas-card': {
    nameField: '{type}.alias',
    fallbackField: '{type}.id',
    useDynamicType: true
  },
  'out-file-show': {
    nameField: '{type}.0.file_name',
    useDynamicType: true
  },
  '.md': {
    nameField: '{type}.content_index',
    useDynamicType: true
  },
  '*': {
    nameField: '{type}.content_index',
    fallbackField: '{type}.title',
    useDynamicType: true
  }
}
