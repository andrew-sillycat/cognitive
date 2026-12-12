import type { InjectionKey, ShallowRef } from 'vue'

// A URL can point to a definition before the design page verifies that it
// exists on the active model. Only a resolved selection can be attached.
type DraftSelection = { kind: 'draft_entity' | 'draft_relation'; id: string }
export const draftSelectionKey: InjectionKey<ShallowRef<DraftSelection | undefined>> = Symbol('draftSelection')
