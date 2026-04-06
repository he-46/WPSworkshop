import React, { useState, useEffect } from 'react'
import { Card, Typography, Button, Space, Input, Table, Tag, Modal, Form, message, Select, Spin } from 'antd'
import { SearchOutlined, PlusOutlined, EditOutlined, DeleteOutlined, EyeOutlined, HistoryOutlined } from '@ant-design/icons'
import { coursesApi, Course } from '../api/courses'
import VersionTimeline from '../components/VersionTimeline'
import VersionDetailModal from '../components/VersionDetailModal'
import { Version } from '../api/backup'

const { Title } = Typography
const { Search } = Input
const { Option } = Select

const CoursesPage: React.FC = () => {
  const [loading, setLoading] = useState(false)
  const [courses, setCourses] = useState<Course[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [searchParams, setSearchParams] = useState({
    keyword: '',
    status: '',
    category: '',
    sortField: '',
    sortOrder: '',
  })
  const [categories, setCategories] = useState<string[]>([])
  const [modalVisible, setModalVisible] = useState(false)
  const [editingCourse, setEditingCourse] = useState<Course | null>(null)
  const [form] = Form.useForm()
  const [versionPanelVisible, setVersionPanelVisible] = useState(false)
  const [versionDetailVisible, setVersionDetailVisible] = useState(false)
  const [selectedVersion, setSelectedVersion] = useState<Version | null>(null)

  const fetchCourses = async () => {
    setLoading(true)
    try {
      const response = await coursesApi.getCourses({
        ...searchParams,
        page,
        pageSize,
      })
      setCourses(response.list)
      setTotal(response.total)
    } catch (error) {
      message.error('获取课程列表失败')
    } finally {
      setLoading(false)
    }
  }

  const fetchCategories = async () => {
    try {
      const data = await coursesApi.getCategories()
      setCategories(data)
    } catch (error) {
      console.error('获取课程分类失败:', error)
    }
  }

  useEffect(() => {
    fetchCourses()
    fetchCategories()
  }, [page, pageSize, searchParams])

  const handleSearch = (value: string) => {
    setSearchParams(prev => ({ ...prev, keyword: value }))
    setPage(1)
  }

  const handleReset = () => {
    setSearchParams({ keyword: '', status: '', category: '', sortField: '', sortOrder: '' })
    setPage(1)
  }

  const handleAdd = () => {
    setEditingCourse(null)
    form.resetFields()
    setModalVisible(true)
  }

  const handleEdit = (course: Course) => {
    setEditingCourse(course)
    form.setFieldsValue(course)
    setModalVisible(true)
  }

  const handleDelete = async (id: number) => {
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除这个课程吗？',
      okText: '确认',
      cancelText: '取消',
      onOk: async () => {
        try {
          await coursesApi.deleteCourse(id)
          message.success('删除成功')
          fetchCourses()
        } catch (error) {
          message.error('删除失败')
        }
      },
    })
  }

  const handleToggleStatus = async (id: number) => {
    try {
      await coursesApi.toggleCourseStatus(id)
      message.success('状态切换成功')
      fetchCourses()
    } catch (error) {
      message.error('状态切换失败')
    }
  }

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields()
      
      if (editingCourse) {
        await coursesApi.updateCourse(editingCourse.id, values)
        message.success('更新成功')
      } else {
        await coursesApi.createCourse(values)
        message.success('创建成功')
      }
      
      setModalVisible(false)
      fetchCourses()
    } catch (error) {
      console.error('提交失败:', error)
    }
  }

  const handleTableChange = (_pagination: any, _filters: any, sorter: any) => {
    if (sorter.field && sorter.order) {
      setSearchParams(prev => ({
        ...prev,
        sortField: sorter.field,
        sortOrder: sorter.order === 'ascend' ? 'ascend' : 'descend',
      }))
    } else {
      setSearchParams(prev => ({
        ...prev,
        sortField: '',
        sortOrder: '',
      }))
    }
  }

  const columns = [
    {
      title: '课程名称',
      dataIndex: 'name',
      key: 'name',
      sorter: true,
    },
    {
      title: '讲师',
      dataIndex: 'instructor',
      key: 'instructor',
    },
    {
      title: '分类',
      dataIndex: 'category',
      key: 'category',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={status === 'published' ? 'green' : 'orange'}>
          {status === 'published' ? '已发布' : '草稿'}
        </Tag>
      ),
    },
    {
      title: '选课人数',
      dataIndex: 'student_count',
      key: 'student_count',
      sorter: true,
    },
    {
      title: '课时',
      dataIndex: 'lesson_count',
      key: 'lesson_count',
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: Course) => (
        <Space>
          <Button
            type="text"
            icon={<EyeOutlined />}
            onClick={() => handleEdit(record)}
          />
          <Button
            type="text"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          />
          <Button
            type="text"
            onClick={() => handleToggleStatus(record.id)}
          >
            {record.status === 'published' ? '下架' : '发布'}
          </Button>
          <Button
            type="text"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDelete(record.id)}
          />
        </Space>
      ),
    },
  ]

  const handleViewVersionHistory = () => {
    setVersionPanelVisible(!versionPanelVisible)
  }

  const handleViewVersionDetail = (version: Version) => {
    setSelectedVersion(version)
    setVersionDetailVisible(true)
  }

  const handleVersionRestore = (versionId: string) => {
    message.success(`已触发恢复到版本: ${versionId}`)
    fetchCourses() // 刷新课程列表
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <Title level={3}>课程管理</Title>
        <Space>
          <Button 
            icon={<HistoryOutlined />} 
            onClick={handleViewVersionHistory}
          >
            版本历史
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            新增课程
          </Button>
        </Space>
      </div>

      <Card>
        <div className="mb-4">
          <Space>
            <Search
              placeholder="搜索课程名称或讲师"
              prefix={<SearchOutlined />}
              style={{ width: 300 }}
              onSearch={handleSearch}
              defaultValue={searchParams.keyword}
            />
            <Select
              placeholder="选择状态"
              style={{ width: 120 }}
              value={searchParams.status || undefined}
              onChange={(value) => setSearchParams(prev => ({ ...prev, status: value }))}
              allowClear
            >
              <Option value="published">已发布</Option>
              <Option value="draft">草稿</Option>
            </Select>
            <Select
              placeholder="选择分类"
              style={{ width: 120 }}
              value={searchParams.category || undefined}
              onChange={(value) => setSearchParams(prev => ({ ...prev, category: value }))}
              allowClear
            >
              {categories.map(cat => (
                <Option key={cat} value={cat}>{cat}</Option>
              ))}
            </Select>
            <Button onClick={handleReset}>重置</Button>
          </Space>
        </div>

        <Spin spinning={loading}>
          <Table
            columns={columns}
            dataSource={courses.map(c => ({ ...c, key: c.id }))}
            pagination={{
              current: page,
              pageSize,
              total,
              showSizeChanger: true,
              showQuickJumper: true,
              showTotal: (total) => `共 ${total} 条`,
              onChange: (page, pageSize) => {
                setPage(page)
                setPageSize(pageSize)
              },
            }}
            onChange={handleTableChange}
          />
        </Spin>
      </Card>

      <Modal
        title={editingCourse ? '编辑课程' : '新增课程'}
        open={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        width={600}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="课程名称"
            rules={[{ required: true, message: '请输入课程名称' }]}
          >
            <Input placeholder="请输入课程名称" />
          </Form.Item>
          <Form.Item
            name="description"
            label="课程描述"
          >
            <Input.TextArea placeholder="请输入课程描述" rows={3} />
          </Form.Item>
          <Form.Item
            name="instructor"
            label="讲师"
          >
            <Input placeholder="请输入讲师姓名" />
          </Form.Item>
          <Form.Item
            name="category"
            label="分类"
          >
            <Select placeholder="请选择分类">
              {categories.map(cat => (
                <Option key={cat} value={cat}>{cat}</Option>
              ))}
            </Select>
          </Form.Item>
          <Form.Item
            name="status"
            label="状态"
            initialValue="draft"
          >
            <Select>
              <Option value="draft">草稿</Option>
              <Option value="published">已发布</Option>
            </Select>
          </Form.Item>
          <Form.Item
            name="lesson_count"
            label="课时"
            rules={[{ pattern: /^\d+$/, message: '请输入数字' }]}
          >
            <Input placeholder="请输入课时数" />
          </Form.Item>
        </Form>
      </Modal>

      {/* 版本历史面板 */}
      {versionPanelVisible && (
        <div className="mt-6">
          <Card 
            title={
              <div className="flex justify-between items-center">
                <span>📜 课程数据版本历史</span>
                <Button 
                  type="text" 
                  icon={<HistoryOutlined />}
                  onClick={() => setVersionPanelVisible(false)}
                >
                  收起
                </Button>
              </div>
            }
            className="shadow-lg"
          >
            <VersionTimeline
              onRestore={handleVersionRestore}
              onViewDetail={handleViewVersionDetail}
              showActions={true}
              limit={20}
            />
          </Card>
        </div>
      )}

      {/* 版本详情模态框 */}
      <VersionDetailModal
        open={versionDetailVisible}
        version={selectedVersion || undefined}
        onClose={() => setVersionDetailVisible(false)}
        onRestore={handleVersionRestore}
      />
    </div>
  )
}

export default CoursesPage
