import type { Ref } from 'vue'
import { ref } from 'vue'

/**
 * 布尔状态管理 Hook
 *
 * @param initialValue - 初始布尔值,默认为 false
 * @returns 包含状态和操作方法的对象
 *
 * @example
 * ```ts
 * const { value: visible, setTrue: show, setFalse: hide, toggle } = useBoolean()
 * show() // visible.value = true
 * hide() // visible.value = false
 * toggle() // visible.value = !visible.value
 * ```
 */
export function useBoolean(initialValue = false) {
  const bool = ref(initialValue)

  const setTrue = () => {
    bool.value = true
  }

  const setFalse = () => {
    bool.value = false
  }

  const toggle = () => {
    bool.value = !bool.value
  }

  const setValue = (value: boolean) => {
    bool.value = value
  }

  return {
    value: bool,
    setTrue,
    setFalse,
    toggle,
    setValue
  }
}

/**
 * 加载状态管理 Hook (useBoolean 的语义化别名)
 *
 * @param initialValue - 初始加载状态,默认为 false
 * @returns 包含 loading 状态和操作方法的对象
 *
 * @example
 * ```ts
 * const { loading, setLoading, toggleLoading } = useLoading()
 * setLoading(true) // 开始加载
 * setLoading(false) // 停止加载
 * ```
 */
export function useLoading(initialValue = false) {
  const { value, setTrue, setFalse, toggle, setValue } = useBoolean(initialValue)

  return {
    loading: value as Ref<boolean>,
    setLoading: setValue,
    toggleLoading: toggle,
    startLoading: setTrue,
    stopLoading: setFalse
  }
}

/**
 * 可见性状态管理 Hook (useBoolean 的语义化别名)
 *
 * @param initialValue - 初始可见状态,默认为 false
 * @returns 包含 visible 状态和操作方法的对象
 *
 * @example
 * ```ts
 * const { visible, setVisible, toggleVisible, show, hide } = useVisible()
 * show() // 显示
 * hide() // 隐藏
 * ```
 */
export function useVisible(initialValue = false) {
  const { value, setTrue, setFalse, toggle, setValue } = useBoolean(initialValue)

  return {
    visible: value as Ref<boolean>,
    setVisible: setValue,
    toggleVisible: toggle,
    show: setTrue,
    hide: setFalse
  }
}

/**
 * 开关状态管理 Hook (useBoolean 的语义化别名)
 *
 * @param initialValue - 初始开关状态,默认为 false
 * @returns 包含 able 状态和操作方法的对象
 *
 * @example
 * ```ts
 * const { able, setAble, toggleAble } = useAble()
 * setAble(true) // 启用
 * setAble(false) // 禁用
 * ```
 */
export function useAble(initialValue = false) {
  const { value, toggle, setValue } = useBoolean(initialValue)

  return {
    able: value as Ref<boolean>,
    setAble: setValue,
    toggleAble: toggle
  }
}
