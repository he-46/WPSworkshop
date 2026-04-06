import Router from '@koa/router';
import { authenticateToken } from '../middleware/auth.js';
import { success, fail } from '../utils/response.js';
import { 
  getVersions, 
  getVersion, 
  restoreVersion, 
  getVersionStats,
  cleanupOldVersions 
} from '../utils/versioning.js';

const router = new Router();

/**
 * @api {get} /api/versions 获取版本列表
 * @apiName GetVersions
 * @apiGroup Version
 * @apiPermission admin
 * 
 * @apiQuery {String} [operation] 操作类型筛选
 * @apiQuery {String} [table] 表名筛选
 * @apiQuery {String} [user] 用户筛选
 * @apiQuery {String} [startDate] 开始日期 (YYYY-MM-DD)
 * @apiQuery {String} [endDate] 结束日期 (YYYY-MM-DD)
 * @apiQuery {Number} [page=1] 页码
 * @apiQuery {Number} [pageSize=20] 每页数量
 * 
 * @apiSuccess {Number} code 状态码 (0=成功)
 * @apiSuccess {String} msg 提示信息
 * @apiSuccess {Object} data 版本数据
 * @apiSuccess {Object[]} data.list 版本列表
 * @apiSuccess {String} data.list.id 版本ID
 * @apiSuccess {String} data.list.timestamp 创建时间
 * @apiSuccess {String} data.list.operation 操作类型
 * @apiSuccess {String} data.list.table 表名
 * @apiSuccess {Number} data.list.record_id 记录ID
 * @apiSuccess {String} data.list.record_name 记录名称
 * @apiSuccess {String} data.list.user 操作用户
 * @apiSuccess {String} data.list.description 操作描述
 * @apiSuccess {Object} data.list.changes 变化数据
 * @apiSuccess {Number} data.total 总数量
 * @apiSuccess {Number} data.page 当前页码
 * @apiSuccess {Number} data.pageSize 每页数量
 * @apiSuccess {Number} data.totalPages 总页数
 */
router.get('/', authenticateToken, async (ctx) => {
  try {
    const filters = {
      operation: ctx.query.operation,
      table: ctx.query.table,
      user: ctx.query.user,
      startDate: ctx.query.startDate,
      endDate: ctx.query.endDate,
      page: ctx.query.page,
      pageSize: ctx.query.pageSize
    };
    
    const result = getVersions(filters);
    success(ctx, result);
  } catch (error) {
    console.error('获取版本列表失败:', error);
    fail(ctx, 500, '获取版本列表失败');
  }
});

/**
 * @api {get} /api/versions/:id 获取版本详情
 * @apiName GetVersion
 * @apiGroup Version
 * @apiPermission admin
 * 
 * @apiParam {String} id 版本ID
 * 
 * @apiSuccess {Number} code 状态码 (0=成功)
 * @apiSuccess {String} msg 提示信息
 * @apiSuccess {Object} data 版本详情
 */
router.get('/:id', authenticateToken, async (ctx) => {
  try {
    const version = getVersion(ctx.params.id);
    success(ctx, version);
  } catch (error) {
    if (error.message.includes('版本不存在')) {
      fail(ctx, 404, error.message);
    } else {
      console.error('获取版本详情失败:', error);
      fail(ctx, 500, '获取版本详情失败');
    }
  }
});

/**
 * @api {post} /api/versions/:id/restore 恢复到指定版本
 * @apiName RestoreVersion
 * @apiGroup Version
 * @apiPermission admin
 * 
 * @apiParam {String} id 版本ID
 * 
 * @apiSuccess {Number} code 状态码 (0=成功)
 * @apiSuccess {String} msg 提示信息
 * @apiSuccess {Object} data 恢复结果
 * @apiSuccess {Object} data.restoredVersion 恢复的版本信息
 * @apiSuccess {Object} data.backupVersion 恢复前创建的备份版本
 * @apiSuccess {String} data.message 恢复消息
 */
router.post('/:id/restore', authenticateToken, async (ctx) => {
  try {
    const user = ctx.state.user?.username || 'unknown';
    const result = restoreVersion(ctx.params.id, user);
    success(ctx, result, '恢复成功');
  } catch (error) {
    if (error.message.includes('版本不存在') || error.message.includes('版本文件不存在')) {
      fail(ctx, 404, error.message);
    } else {
      console.error('恢复版本失败:', error);
      fail(ctx, 500, '恢复版本失败');
    }
  }
});

/**
 * @api {delete} /api/versions/:id 删除版本
 * @apiName DeleteVersion
 * @apiGroup Version
 * @apiPermission admin
 * 
 * @apiParam {String} id 版本ID
 * 
 * @apiSuccess {Number} code 状态码 (0=成功)
 * @apiSuccess {String} msg 提示信息
 * @apiSuccess {Object} data 删除结果
 */
router.delete('/:id', authenticateToken, async (ctx) => {
  try {
    // 注意：这里实际上不删除单个版本，而是通过cleanupOldVersions批量清理
    // 保留这个API接口用于未来扩展
    fail(ctx, 400, '请使用清理接口批量删除旧版本');
  } catch (error) {
    console.error('删除版本失败:', error);
    fail(ctx, 500, '删除版本失败');
  }
});

/**
 * @api {get} /api/versions/stats 获取版本统计
 * @apiName GetVersionStats
 * @apiGroup Version
 * @apiPermission admin
 * 
 * @apiSuccess {Number} code 状态码 (0=成功)
 * @apiSuccess {String} msg 提示信息
 * @apiSuccess {Object} data 统计信息
 */
router.get('/stats', authenticateToken, async (ctx) => {
  try {
    const stats = getVersionStats();
    success(ctx, stats);
  } catch (error) {
    console.error('获取版本统计失败:', error);
    fail(ctx, 500, '获取版本统计失败');
  }
});

/**
 * @api {post} /api/versions/cleanup 清理旧版本
 * @apiName CleanupVersions
 * @apiGroup Version
 * @apiPermission admin
 * 
 * @apiQuery {Number} [keepCount=30] 保留的版本数量
 * 
 * @apiSuccess {Number} code 状态码 (0=成功)
 * @apiSuccess {String} msg 提示信息
 * @apiSuccess {Object} data 清理结果
 * @apiSuccess {Number} data.deletedCount 删除的版本数量
 */
router.post('/cleanup', authenticateToken, async (ctx) => {
  try {
    const keepCount = Number(ctx.query.keepCount) || 30;
    const deletedCount = cleanupOldVersions(keepCount);
    success(ctx, { deletedCount }, `清理了 ${deletedCount} 个旧版本`);
  } catch (error) {
    console.error('清理旧版本失败:', error);
    fail(ctx, 500, '清理旧版本失败');
  }
});

/**
 * @api {post} /api/versions/manual-backup 手动创建备份
 * @apiName ManualBackup
 * @apiGroup Version
 * @apiPermission admin
 * 
 * @apiBody {String} description 备份描述
 * 
 * @apiSuccess {Number} code 状态码 (0=成功)
 * @apiSuccess {String} msg 提示信息
 * @apiSuccess {Object} data 创建的版本信息
 */
router.post('/manual-backup', authenticateToken, async (ctx) => {
  try {
    const { description = '手动备份' } = ctx.request.body;
    const user = ctx.state.user?.username || 'unknown';
    
    // 导入createVersion函数
    const { createVersion } = await import('../utils/versioning.js');
    
    const version = createVersion({
      operation: 'manual_backup',
      table: 'all',
      record_id: 0,
      record_name: '手动备份',
      user,
      changes: {
        before: null,
        after: { timestamp: new Date().toISOString() }
      },
      description
    });
    
    success(ctx, version, '手动备份创建成功');
  } catch (error) {
    console.error('手动创建备份失败:', error);
    fail(ctx, 500, '手动创建备份失败');
  }
});

export default router;
