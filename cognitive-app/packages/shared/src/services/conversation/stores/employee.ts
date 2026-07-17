/**
 * Employee Store - 数智员工状态管理
 *
 * 管理当前选中的数智员工信息
 */

import { createLogger } from '@dintal/common'
import { defineStore } from 'pinia'
import { get_digital_employee_metadata_space_api_digital_employees_metadata__agent_id__get } from '../../../api/agent'
import { getUserEmployee } from '../../../api/employee'
import type {
  DEEmployeeDTO,
  DEEmployeeMetaDTO,
  SkillsOrderItemDTO
} from '../../../api/employee/types'
import type { WorkspaceFileItem } from '../../../types/workspace'

const logger = createLogger('EmployeeStore')

/**
 * Employee Store State 类型定义
 */
interface EmployeeState {
  /** 当前选中的数智员工 */
  currentEmployee: DEEmployeeDTO | null
  /** 员工元数据 */
  metadata: DEEmployeeMetaDTO | null
  /** 是否正在加载员工信息 */
  isLoadingEmployee: boolean
  /** 是否正在加载元数据 */
  isLoadingMetadata: boolean
  /** 待发送的技能 (从技能列表点击进入时使用,新会话时自动发送) */
  pendingSkill: SkillsOrderItemDTO | null
  /** 当前文件 (从文件列表点击进入时使用,用于显示文件相关信息) */
  currentFile: WorkspaceFileItem | null
}

export const useEmployeeStore = defineStore('conversation-employee', {
  // ==================== State ====================
  state: (): EmployeeState => ({
    currentEmployee: null,
    metadata: null,
    isLoadingEmployee: false,
    isLoadingMetadata: false,
    pendingSkill: null,
    currentFile: null
  }),

  // ==================== Getters ====================
  getters: {
    /** 是否已选择员工 */
    hasEmployee: state => state.currentEmployee !== null,

    /** 当前员工 实例 ID */
    employeeId: state => state.currentEmployee?.employeeInstId || '',

    /** 当前员工名称 */
    employeeName: state => state.currentEmployee?.name || '',

    /** 当前员工头像 */
    employeeAvatar: state => state.currentEmployee?.avatar || '',

    /** 当前员工描述 */
    employeeDescription: state => state.currentEmployee?.description || '',

    /** 当前员工元数据 */
    employeeMetadata: state => state.metadata || ({} as DEEmployeeMetaDTO)
  },

  // ==================== Actions ====================
  actions: {
    /**
     * 设置当前员工 (从列表进入时使用)
     * @param employee - 员工信息
     */
    setEmployee(employee: DEEmployeeDTO) {
      this.currentEmployee = employee
      logger.info('Employee set', { employeeId: employee.id, name: employee.name })
    },

    /**
     * 通过员工 ID 设置当前员工
     * 如果 currentEmployee 没有值,会自动调用接口获取详情和元数据
     * 如果 currentEmployee 存在但 metadata 不存在,只获取 metadata
     *
     * @param employeeId - 员工 ID
     */
    async setEmployeeId(employeeId: string): Promise<void> {
      try {
        logger.info('Setting employee by ID', { employeeId })

        // 判断是否需要获取员工详情
        const needsEmployee = !this.currentEmployee || this.currentEmployee.id !== employeeId

        // 判断是否需要获取元数据
        const needsMetadata =
          needsEmployee || (this.currentEmployee?.id === employeeId && !this.metadata)

        // 1. 获取员工详情 (如果需要)
        if (needsEmployee) {
          this.isLoadingEmployee = true

          const employeeResult = await getUserEmployee(employeeId)

          if (employeeResult.error || !employeeResult.data) {
            throw new Error('Failed to get employee details')
          }

          this.currentEmployee = employeeResult.data
          logger.info('Employee details loaded', {
            employeeId,
            name: this.currentEmployee.name
          })
        } else {
          logger.info('Employee already exists', { employeeId })
        }

        // 2. 获取员工元数据 (如果需要)
        if (needsMetadata) {
          this.isLoadingMetadata = true

          const metadataResult =
            await get_digital_employee_metadata_space_api_digital_employees_metadata__agent_id__get(
              employeeId
            )

          this.metadata = metadataResult.data ?? null
          logger.info('Metadata loaded', {
            employeeId,
            hasMetadata: this.metadata !== null
          })
        } else {
          logger.info('Metadata already exists', { employeeId })
        }

        logger.info('Employee set successfully', {
          employeeId,
          name: this.currentEmployee?.name,
          hasMetadata: this.metadata !== null
        })
      } catch (error) {
        logger.error('Failed to load employee', { employeeId, error })
        throw error
      } finally {
        this.isLoadingEmployee = false
        this.isLoadingMetadata = false
      }
    },

    /**
     * 清空当前员工
     */
    clearEmployee() {
      this.currentEmployee = null
      this.metadata = null
      this.clearPendingSkill()
      this.clearCurrentFile()
      logger.info('Employee cleared')
    },

    /**
     * 设置待发送的技能
     * @param skill - 技能信息
     */
    setPendingSkill(skill: SkillsOrderItemDTO | null) {
      this.pendingSkill = skill
      logger.info('Pending skill set', { skillName: skill?.name })
    },

    /**
     * 清空待发送的技能
     */
    clearPendingSkill() {
      this.pendingSkill = null
      logger.info('Pending skill cleared')
    },

    /**
     * 设置当前文件
     * @param file - 文件信息
     */
    setCurrentFile(file: WorkspaceFileItem | null) {
      this.currentFile = file
      logger.info('Current file set', { fileName: file?.name })
    },

    /**
     * 清空当前文件
     */
    clearCurrentFile() {
      this.currentFile = null
      logger.info('Current file cleared')
    }
  }
})
