import React, { useState, useEffect } from 'react';
import { Card, List, Tag, Button, Space, Typography, Empty, Spin, Modal, message, Select, DatePicker, Input } from 'antd';
import { HistoryOutlined, ReloadOutlined, FilterOutlined, SearchOutlined } from '@ant-design/icons';
import { backupApi, Version } from '../api/backup';
import dayjs from 'dayjs';

const { Text } = Typography;
const { Option } = Select;
const { RangePicker } = DatePicker;

interface VersionTimelineProps {
  onRestore?: (versionId: string) => void;
  onViewDetail?: (version: Version) => void;
  showActions?: boolean;
  limit?: number;
}

const VersionTimeline: React.FC<VersionTimelineProps> = ({
  onRestore,
  onViewDetail,
  showActions = true,
  limit = 10
}) => {
  const [loading, setLoading] = useState(false);
  const [versions, setVersions] = useState<Version[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(limit);
  const [filters, setFilters] = useState({
    operation: '',
    table: '',
    user: '',
    startDate: '',
    endDate: '',
    keyword: ''
  });

  const fetchVersions = async () => {
    setLoading(true);
    try {
      const params = {
        ...filters,
        page,
        pageSize,
        startDate: filters.startDate || undefined,
        endDate: filters.endDate || undefined
      };
      
      // 清除空值
      Object.keys(params).forEach(key => {
        if (params[key as keyof typeof params] === '') {
          delete params[key as keyof typeof params];
        }
      });

      const response = await backupApi.getVersions(params);
      setVersions(response.data.list);
      setTotal(response.data.total);
    } catch (error) {
      message.error('获取版本历史失败');
      console.error(error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchVersions();
  }, [page, pageSize, filters]);

  const handleRestore = (versionId: string) => {
    Modal.confirm({
      title: '确认恢复',
      content: '确定要恢复到该版本吗？恢复操作将创建新的备份版本，当前数据将被替换。',
      okText: '确认恢复',
      cancelText: '取消',
      okType: 'danger',
      onOk: async () => {
        try {
          await backupApi.restoreVersion(versionId);
          message.success('恢复成功');
          fetchVersions();
          if (onRestore) {
            onRestore(versionId);
          }
        } catch (error) {
          message.error('恢复失败');
        }
      }
    });
  };

  const handleDateChange = (dates: any) => {
    if (dates && dates.length === 2) {
      setFilters(prev => ({
        ...prev,
        startDate: dates[0].format('YYYY-MM-DD'),
        endDate: dates[1].format('YYYY-MM-DD')
      }));
      setPage(1);
    } else {
      setFilters(prev => ({
        ...prev,
        startDate: '',
        endDate: ''
      }));
    }
  };

  const handleFilterChange = (key: string, value: string) => {
    setFilters(prev => ({
      ...prev,
      [key]: value
    }));
    setPage(1);
  };

  const handleResetFilters = () => {
    setFilters({
      operation: '',
      table: '',
      user: '',
      startDate: '',
      endDate: '',
      keyword: ''
    });
    setPage(1);
  };

  const getOperationColor = (operation: string) => {
    const colorMap: Record<string, string> = {
      'create_course': 'green',
      'update_course': 'blue',
      'delete_course': 'red',
      'toggle_course_status': 'orange',
      'create_student': 'green',
      'update_student': 'blue',
      'delete_student': 'red',
      'manual_backup': 'purple',
      'restore_database': 'cyan'
    };
    return colorMap[operation] || 'default';
  };

  const getTableColor = (table: string) => {
    return table === 'courses' ? 'geekblue' : 'magenta';
  };

  return (
    <Card
      title={
        <Space>
          <HistoryOutlined />
          <span>版本历史</span>
          <Tag color="blue">{total} 个版本</Tag>
        </Space>
      }
      extra={
        <Space>
          <Button
            icon={<ReloadOutlined />}
            onClick={fetchVersions}
            loading={loading}
          >
            刷新
          </Button>
        </Space>
      }
    >
      {/* 筛选器 */}
      <div style={{ marginBottom: 16 }}>
        <Space wrap>
          <Select
            placeholder="操作类型"
            style={{ width: 120 }}
            value={filters.operation || undefined}
            onChange={(value) => handleFilterChange('operation', value)}
            allowClear
          >
            <Option value="create_course">创建课程</Option>
            <Option value="update_course">更新课程</Option>
            <Option value="delete_course">删除课程</Option>
            <Option value="toggle_course_status">切换状态</Option>
            <Option value="create_student">创建学生</Option>
            <Option value="update_student">更新学生</Option>
            <Option value="delete_student">删除学生</Option>
            <Option value="manual_backup">手动备份</Option>
            <Option value="restore_database">恢复操作</Option>
          </Select>

          <Select
            placeholder="数据表"
            style={{ width: 100 }}
            value={filters.table || undefined}
            onChange={(value) => handleFilterChange('table', value)}
            allowClear
          >
            <Option value="courses">课程</Option>
            <Option value="students">学生</Option>
            <Option value="all">全部</Option>
          </Select>

          <RangePicker
            placeholder={['开始日期', '结束日期']}
            onChange={handleDateChange}
            value={
              filters.startDate && filters.endDate
                ? [dayjs(filters.startDate), dayjs(filters.endDate)]
                : null
            }
          />

          <Input
            placeholder="搜索记录名称"
            prefix={<SearchOutlined />}
            style={{ width: 200 }}
            value={filters.keyword}
            onChange={(e) => handleFilterChange('keyword', e.target.value)}
            allowClear
          />

          <Button
            icon={<FilterOutlined />}
            onClick={handleResetFilters}
          >
            重置筛选
          </Button>
        </Space>
      </div>

      {/* 版本列表 */}
      <Spin spinning={loading}>
        {versions.length === 0 ? (
          <Empty description="暂无版本历史" />
        ) : (
          <List
            dataSource={versions}
            renderItem={(version) => (
              <List.Item
                key={version.id}
                actions={
                  showActions
                    ? [
                        <Button
                          key="detail"
                          type="link"
                          size="small"
                          onClick={() => onViewDetail && onViewDetail(version)}
                        >
                          查看详情
                        </Button>,
                        <Button
                          key="restore"
                          type="link"
                          size="small"
                          danger
                          onClick={() => handleRestore(version.id)}
                        >
                          恢复到此版本
                        </Button>
                      ]
                    : []
                }
              >
                <List.Item.Meta
                  avatar={
                    <div style={{ fontSize: '24px' }}>
                      {backupApi.getOperationIcon(version.operation)}
                    </div>
                  }
                  title={
                    <Space>
                      <Text strong>{backupApi.getChangeSummary(version)}</Text>
                      <Tag color={getOperationColor(version.operation)}>
                        {backupApi.formatOperation(version.operation)}
                      </Tag>
                      <Tag color={getTableColor(version.table)}>
                        {version.table === 'courses' ? '课程' : version.table === 'students' ? '学生' : '全部'}
                      </Tag>
                    </Space>
                  }
                  description={
                    <Space direction="vertical" size={2}>
                      <Text type="secondary">
                        <Space>
                          <span>👤 {version.user}</span>
                          <span>🕒 {backupApi.formatTime(version.timestamp)}</span>
                          <span>({dayjs(version.timestamp).format('YYYY-MM-DD HH:mm:ss')})</span>
                        </Space>
                      </Text>
                      {version.description && (
                        <Text type="secondary">{version.description}</Text>
                      )}
                    </Space>
                  }
                />
              </List.Item>
            )}
            pagination={
              total > pageSize
                ? {
                    current: page,
                    pageSize,
                    total,
                    showSizeChanger: true,
                    showQuickJumper: true,
                    showTotal: (total) => `共 ${total} 条`,
                    onChange: (page, pageSize) => {
                      setPage(page);
                      setPageSize(pageSize);
                    }
                  }
                : false
            }
          />
        )}
      </Spin>
    </Card>
  );
};

export default VersionTimeline;
