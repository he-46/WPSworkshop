import React, { useState, useEffect } from 'react';
import { Modal, Descriptions, Tag, Typography, Card, Space, Button, message, Divider, Table } from 'antd';
import { backupApi, Version } from '../api/backup';
import dayjs from 'dayjs';

const { Title, Text } = Typography;

interface VersionDetailModalProps {
  open: boolean;
  versionId?: string;
  version?: Version;
  onClose: () => void;
  onRestore?: (versionId: string) => void;
}

const VersionDetailModal: React.FC<VersionDetailModalProps> = ({
  open,
  versionId,
  version: propVersion,
  onClose,
  onRestore
}) => {
  const [loading, setLoading] = useState(false);
  const [version, setVersion] = useState<Version | null>(propVersion || null);

  useEffect(() => {
    if (open && versionId && !propVersion) {
      fetchVersion();
    } else if (propVersion) {
      setVersion(propVersion);
    }
  }, [open, versionId, propVersion]);

  const fetchVersion = async () => {
    if (!versionId) return;
    
    setLoading(true);
    try {
      const data = await backupApi.getVersion(versionId);
      setVersion(data);
    } catch (error) {
      message.error('获取版本详情失败');
      console.error(error);
    } finally {
      setLoading(false);
    }
  };

  const handleRestore = () => {
    if (!version) return;
    
    Modal.confirm({
      title: '确认恢复到该版本',
      content: (
        <div>
          <p>确定要恢复到该版本吗？此操作将：</p>
          <ul>
            <li>创建当前状态的备份</li>
            <li>用该版本的数据替换当前数据库</li>
            <li>无法撤销（但可以恢复到恢复前的备份）</li>
          </ul>
          <p><strong>版本信息：</strong> {backupApi.getChangeSummary(version)}</p>
          <p><strong>时间：</strong> {dayjs(version.timestamp).format('YYYY-MM-DD HH:mm:ss')}</p>
        </div>
      ),
      okText: '确认恢复',
      cancelText: '取消',
      okType: 'danger',
      width: 600,
      onOk: async () => {
        try {
          await backupApi.restoreVersion(version.id);
          message.success('恢复成功');
          onClose();
          if (onRestore) {
            onRestore(version.id);
          }
        } catch (error) {
          message.error('恢复失败');
        }
      }
    });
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

  const renderChanges = () => {
    if (!version?.changes) return null;

    const { before, after } = version.changes;
    const operation = version.operation;

    if (!before && !after) return <Text type="secondary">无变化数据</Text>;

    if (operation === 'create_course' || operation === 'create_student') {
      return (
        <Card title="创建的数据" size="small">
          <Descriptions column={1} size="small">
            {Object.entries(after || {}).map(([key, value]) => (
              <Descriptions.Item key={key} label={key}>
                {typeof value === 'object' ? JSON.stringify(value) : String(value)}
              </Descriptions.Item>
            ))}
          </Descriptions>
        </Card>
      );
    }

    if (operation === 'delete_course' || operation === 'delete_student') {
      return (
        <Card title="删除的数据" size="small">
          <Descriptions column={1} size="small">
            {Object.entries(before || {}).map(([key, value]) => (
              <Descriptions.Item key={key} label={key}>
                {typeof value === 'object' ? JSON.stringify(value) : String(value)}
              </Descriptions.Item>
            ))}
          </Descriptions>
        </Card>
      );
    }

    if (operation === 'update_course' || operation === 'update_student') {
      if (!before || !after) return null;

      const changes = [];
      for (const key in before) {
        if (before[key] !== after[key]) {
          changes.push({
            field: key,
            before: before[key],
            after: after[key]
          });
        }
      }

      if (changes.length === 0) {
        return <Text type="secondary">数据无变化</Text>;
      }

      return (
        <Card title="数据变化" size="small">
          <Table
            size="small"
            columns={[
              { title: '字段', dataIndex: 'field', key: 'field' },
              { 
                title: '修改前', 
                dataIndex: 'before', 
                key: 'before',
                render: (value) => (
                  <Text type="secondary" delete>
                    {typeof value === 'object' ? JSON.stringify(value) : String(value)}
                  </Text>
                )
              },
              { 
                title: '修改后', 
                dataIndex: 'after', 
                key: 'after',
                render: (value) => (
                  <Text strong>
                    {typeof value === 'object' ? JSON.stringify(value) : String(value)}
                  </Text>
                )
              }
            ]}
            dataSource={changes}
            pagination={false}
          />
        </Card>
      );
    }

    if (operation === 'toggle_course_status') {
      return (
        <Card title="状态变化" size="small">
          <Space>
            <Tag color="red">{before?.status}</Tag>
            <Text>→</Text>
            <Tag color="green">{after?.status}</Tag>
          </Space>
        </Card>
      );
    }

    return (
      <Card title="变化数据" size="small">
        <Descriptions column={2} size="small">
          <Descriptions.Item label="修改前">
            <pre style={{ margin: 0, fontSize: '12px' }}>
              {JSON.stringify(before, null, 2)}
            </pre>
          </Descriptions.Item>
          <Descriptions.Item label="修改后">
            <pre style={{ margin: 0, fontSize: '12px' }}>
              {JSON.stringify(after, null, 2)}
            </pre>
          </Descriptions.Item>
        </Descriptions>
      </Card>
    );
  };

  if (!version) {
    return (
      <Modal
        open={open}
        title="版本详情"
        onCancel={onClose}
        footer={null}
        width={800}
      >
        <div style={{ textAlign: 'center', padding: '40px 0' }}>
          <Text type="secondary">版本信息加载中...</Text>
        </div>
      </Modal>
    );
  }

  return (
    <Modal
      open={open}
      title={
        <Space>
          <span>版本详情</span>
          <Tag color={getOperationColor(version.operation)}>
            {backupApi.formatOperation(version.operation)}
          </Tag>
        </Space>
      }
      onCancel={onClose}
      width={800}
      footer={
        <Space>
          <Button onClick={onClose}>关闭</Button>
          {onRestore && (
            <Button type="primary" danger onClick={handleRestore}>
              恢复到此版本
            </Button>
          )}
        </Space>
      }
    >
      <Spin spinning={loading}>
        <Descriptions column={2} bordered size="small">
          <Descriptions.Item label="版本ID">
            <Text copyable>{version.id}</Text>
          </Descriptions.Item>
          <Descriptions.Item label="操作时间">
            {dayjs(version.timestamp).format('YYYY-MM-DD HH:mm:ss')}
            <br />
            <Text type="secondary">({backupApi.formatTime(version.timestamp)})</Text>
          </Descriptions.Item>
          <Descriptions.Item label="操作类型">
            <Tag color={getOperationColor(version.operation)}>
              {backupApi.formatOperation(version.operation)}
            </Tag>
          </Descriptions.Item>
          <Descriptions.Item label="数据表">
            <Tag color={version.table === 'courses' ? 'geekblue' : 'magenta'}>
              {version.table === 'courses' ? '课程表' : 
               version.table === 'students' ? '学生表' : '全部'}
            </Tag>
          </Descriptions.Item>
          <Descriptions.Item label="记录ID">{version.record_id}</Descriptions.Item>
          <Descriptions.Item label="记录名称">
            <Text strong>{version.record_name}</Text>
          </Descriptions.Item>
          <Descriptions.Item label="操作用户">
            <Tag>👤 {version.user}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="文件大小">
            {(version.size / 1024).toFixed(2)} KB
          </Descriptions.Item>
          <Descriptions.Item label="操作描述" span={2}>
            {version.description}
          </Descriptions.Item>
        </Descriptions>

        <Divider />

        <Title level={5}>变化详情</Title>
        {renderChanges()}

        <Divider />

        <Card title="技术信息" size="small">
          <Descriptions column={1} size="small">
            <Descriptions.Item label="版本文件">
              <Text code>{version.file}</Text>
            </Descriptions.Item>
            <Descriptions.Item label="原始时间戳">
              <Text type="secondary">{version.timestamp}</Text>
            </Descriptions.Item>
          </Descriptions>
        </Card>
      </Spin>
    </Modal>
  );
};

// 添加缺失的Spin组件导入
import { Spin } from 'antd';

export default VersionDetailModal;
