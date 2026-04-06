import request from './request';

export interface Version {
  id: string;
  timestamp: string;
  operation: string;
  table: string;
  record_id: number;
  record_name: string;
  user: string;
  description: string;
  changes: {
    before: any;
    after: any;
  };
  file: string;
  size: number;
}

export interface VersionListResponse {
  code: number;
  msg: string;
  data: {
    list: Version[];
    total: number;
    page: number;
    pageSize: number;
    totalPages: number;
  };
}

export interface VersionStats {
  total: number;
  byOperation: Record<string, number>;
  byTable: Record<string, number>;
  byUser: Record<string, number>;
  recentActivity: Array<{
    id: string;
    timestamp: string;
    operation: string;
    record_name: string;
    user: string;
  }>;
}

export interface RestoreResponse {
  restoredVersion: Version;
  backupVersion: Version;
  message: string;
}

export interface CleanupResponse {
  deletedCount: number;
}

export interface ManualBackupRequest {
  description?: string;
}

class BackupApi {
  /**
   * 获取版本列表
   */
  async getVersions(params?: {
    operation?: string;
    table?: string;
    user?: string;
    startDate?: string;
    endDate?: string;
    page?: number;
    pageSize?: number;
  }): Promise<VersionListResponse> {
    return request.get('/versions', { params });
  }

  /**
   * 获取版本详情
   */
  async getVersion(id: string): Promise<Version> {
    return request.get(`/versions/${id}`);
  }

  /**
   * 恢复到指定版本
   */
  async restoreVersion(id: string): Promise<RestoreResponse> {
    return request.post(`/versions/${id}/restore`);
  }

  /**
   * 获取版本统计
   */
  async getVersionStats(): Promise<VersionStats> {
    return request.get('/versions/stats');
  }

  /**
   * 清理旧版本
   */
  async cleanupVersions(keepCount: number = 30): Promise<CleanupResponse> {
    return request.post('/versions/cleanup', null, {
      params: { keepCount }
    });
  }

  /**
   * 手动创建备份
   */
  async createManualBackup(description: string = '手动备份'): Promise<Version> {
    return request.post('/versions/manual-backup', { description });
  }

  /**
   * 格式化操作类型显示
   */
  formatOperation(operation: string): string {
    const map: Record<string, string> = {
      'create_course': '创建课程',
      'update_course': '更新课程',
      'delete_course': '删除课程',
      'toggle_course_status': '切换课程状态',
      'create_student': '创建学生',
      'update_student': '更新学生',
      'delete_student': '删除学生',
      'manual_backup': '手动备份',
      'restore_database': '恢复数据库'
    };
    return map[operation] || operation;
  }

  /**
   * 格式化操作图标
   */
  getOperationIcon(operation: string): string {
    const map: Record<string, string> = {
      'create_course': '➕',
      'update_course': '✏️',
      'delete_course': '🗑️',
      'toggle_course_status': '🔄',
      'create_student': '➕',
      'update_student': '✏️',
      'delete_student': '🗑️',
      'manual_backup': '💾',
      'restore_database': '⏪'
    };
    return map[operation] || '📝';
  }

  /**
   * 格式化时间显示
   */
  formatTime(timestamp: string): string {
    const date = new Date(timestamp);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMs / 3600000);
    const diffDays = Math.floor(diffMs / 86400000);

    if (diffMins < 1) {
      return '刚刚';
    } else if (diffMins < 60) {
      return `${diffMins}分钟前`;
    } else if (diffHours < 24) {
      return `${diffHours}小时前`;
    } else if (diffDays < 7) {
      return `${diffDays}天前`;
    } else {
      return date.toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
      });
    }
  }

  /**
   * 获取变化摘要
   */
  getChangeSummary(version: Version): string {
    const { operation, changes, record_name } = version;
    
    if (!changes) return '';

    switch (operation) {
      case 'create_course':
        return `创建课程 "${record_name}"`;
      case 'update_course':
        if (changes.before && changes.after) {
          const changesList = [];
          if (changes.before.name !== changes.after.name) {
            changesList.push(`名称: ${changes.before.name} → ${changes.after.name}`);
          }
          if (changes.before.status !== changes.after.status) {
            changesList.push(`状态: ${changes.before.status} → ${changes.after.status}`);
          }
          if (changes.before.category !== changes.after.category) {
            changesList.push(`分类: ${changes.before.category} → ${changes.after.category}`);
          }
          return changesList.length > 0 ? changesList.join(', ') : '更新了课程信息';
        }
        return `更新课程 "${record_name}"`;
      case 'delete_course':
        return `删除课程 "${record_name}"`;
      case 'toggle_course_status':
        return `切换课程状态: ${changes.before?.status} → ${changes.after?.status}`;
      case 'create_student':
        return `创建学生 "${record_name}"`;
      case 'update_student':
        if (changes.before && changes.after) {
          const changesList = [];
          if (changes.before.name !== changes.after.name) {
            changesList.push(`姓名: ${changes.before.name} → ${changes.after.name}`);
          }
          if (changes.before.class_name !== changes.after.class_name) {
            changesList.push(`班级: ${changes.before.class_name} → ${changes.after.class_name}`);
          }
          if (changes.before.status !== changes.after.status) {
            changesList.push(`状态: ${changes.before.status} → ${changes.after.status}`);
          }
          return changesList.length > 0 ? changesList.join(', ') : '更新了学生信息';
        }
        return `更新学生 "${record_name}"`;
      case 'delete_student':
        return `删除学生 "${record_name}"`;
      case 'manual_backup':
        return '手动创建备份';
      case 'restore_database':
        return `恢复到版本: ${changes.after?.target_version || '未知版本'}`;
      default:
        return version.description || '未知操作';
    }
  }
}

export const backupApi = new BackupApi();
export default backupApi;
