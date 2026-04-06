import React, { useState, useEffect } from 'react'
import { Card, Typography, Button, Space, Input, Table, Tag, Modal, Form, message, Select, Spin } from 'antd'
import { SearchOutlined, PlusOutlined, EditOutlined, DeleteOutlined, EyeOutlined, HistoryOutlined } from '@ant-design/icons'
import { studentsApi, Student } from '../api/students'
import { coursesApi } from '../api/courses'
import VersionTimeline from '../components/VersionTimeline'
import VersionDetailModal from '../components/VersionDetailModal'
import { Version } from '../api/backup'

const { Title } = Typography
const { Search } = Input
const { Option } = Select

const StudentsPage: React.FC = () => {
  const [loading, setLoading] = useState(false)
  const [students, setStudents] = useState<Student[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(10)
  const [searchParams, setSearchParams] = useState({
    keyword: '',
    className: '',
    status: '',
  })
  const [classes, setClasses] = useState<string[]>([])
  const [courses, setCourses] = useState<Array<{ id: number; name: string }>>([])
  const [modalVisible, setModalVisible] = useState(false)
  const [editingStudent, setEditingStudent] = useState<Student | null>(null)
  const [form] = Form.useForm()
  const [versionModalVisible, setVersionModalVisible] = useState(false)
  const [versionDetailVisible, setVersionDetailVisible] = useState(false)
  const [selectedVersion, setSelectedVersion] = useState<Version | null>(null)

  const fetchStudents = async () => {
    setLoading(true)
    try {
      const response = await studentsApi.getStudents({
        ...searchParams,
        page,
        pageSize,
      })
      setStudents(response.list)
      setTotal(response.total)
    } catch (error) {
      message.error('获取学生列表失败')
    } finally {
      setLoading(false)
    }
  }

  const fetchClasses = async () => {
    try {
      const data = await studentsApi.getClasses()
      setClasses(data)
    } catch (error) {
      console.error('获取班级列表失败:', error)
    }
  }

  const fetchCourses = async () => {
    try {
      const response = await coursesApi.getCourses({ page: 1, pageSize: 100 })
      setCourses(response.list.map((course: { id: number; name: string }) => ({ 
        id: course.id, 
        name: course.name 
      })))
    } catch (error) {
      console.error('获取课程列表失败:', error)
    }
  }

  useEffect(() => {
    fetchStudents()
    fetchClasses()
    fetchCourses()
  }, [page, pageSize, searchParams])

  const handleSearch = (value: string) => {
    setSearchParams(prev => ({ ...prev, keyword: value }))
    setPage(1)
  }

  const handleReset = () => {
    setSearchParams({ keyword: '', className: '', status: '' })
    setPage(1)
  }

  const handleAdd = () => {
    setEditingStudent(null)
    form.resetFields()
    setModalVisible(true)
  }

  const handleEdit = (student: Student) => {
    setEditingStudent(student)
    form.setFieldsValue({
      ...student,
      course_ids: student.course_ids || [],
    })
    setModalVisible(true)
  }

  const handleDelete = async (id: number) => {
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除这个学生吗？',
      okText: '确认',
      cancelText: '取消',
      onOk: async () => {
        try {
          await studentsApi.deleteStudent(id)
          message.success('删除成功')
          fetchStudents()
        } catch (error) {
          message.error('删除失败')
        }
      },
    })
  }

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields()
      
      if (editingStudent) {
        await studentsApi.updateStudent(editingStudent.id, values)
        message.success('更新成功')
      } else {
        await studentsApi.createStudent(values)
        message.success('创建成功')
      }
      
      setModalVisible(false)
      fetchStudents()
    } catch (error) {
      console.error('提交失败:', error)
    }
  }

  const columns = [
    {
      title: '姓名',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '学号',
      dataIndex: 'student_no',
      key: 'student_no',
    },
    {
      title: '班级',
      dataIndex: 'class_name',
      key: 'class_name',
    },
    {
      title: '联系方式',
      dataIndex: 'phone',
      key: 'phone',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={status === 'active' ? 'green' : 'red'}>
          {status === 'active' ? '活跃' : '非活跃'}
        </Tag>
      ),
    },
    {
      title: '选课数量',
      key: 'course_count',
      render: (_: any, record: Student) => record.course_ids?.length || 0,
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: Student) => (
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
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDelete(record.id)}
          />
        </Space>
      ),
    },
  ]

  const handleViewVersionHistory = () => {
    setVersionModalVisible(true)
  }

  const handleViewVersionDetail = (version: Version) => {
    setSelectedVersion(version)
    setVersionDetailVisible(true)
  }

  const handleVersionRestore = (versionId: string) => {
    message.success(`已触发恢复到版本: ${versionId}`)
    fetchStudents() // 刷新学生列表
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-6">
        <Title level={3}>学生管理</Title>
        <Space>
          <Button 
            icon={<HistoryOutlined />} 
            onClick={handleViewVersionHistory}
          >
            版本历史
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            新增学生
          </Button>
        </Space>
      </div>

      <Card>
        <div className="mb-4">
          <Space>
            <Search
              placeholder="搜索姓名或学号"
              prefix={<SearchOutlined />}
              style={{ width: 300 }}
              onSearch={handleSearch}
              defaultValue={searchParams.keyword}
            />
            <Select
              placeholder="选择班级"
              style={{ width: 120 }}
              value={searchParams.className || undefined}
              onChange={(value) => setSearchParams(prev => ({ ...prev, className: value }))}
              allowClear
            >
              {classes.map(cls => (
                <Option key={cls} value={cls}>{cls}</Option>
              ))}
            </Select>
            <Select
              placeholder="选择状态"
              style={{ width: 120 }}
              value={searchParams.status || undefined}
              onChange={(value) => setSearchParams(prev => ({ ...prev, status: value }))}
              allowClear
            >
              <Option value="active">活跃</Option>
              <Option value="inactive">非活跃</Option>
            </Select>
            <Button onClick={handleReset}>重置</Button>
          </Space>
        </div>

        <Spin spinning={loading}>
          <Table
            columns={columns}
            dataSource={students.map(s => ({ ...s, key: s.id }))}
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
          />
        </Spin>
      </Card>

      <Modal
        title={editingStudent ? '编辑学生' : '新增学生'}
        open={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        width={600}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="姓名"
            rules={[{ required: true, message: '请输入姓名' }]}
          >
            <Input placeholder="请输入姓名" />
          </Form.Item>
          <Form.Item
            name="student_no"
            label="学号"
            rules={[{ required: true, message: '请输入学号' }]}
          >
            <Input placeholder="请输入学号" disabled={!!editingStudent} />
          </Form.Item>
          <Form.Item
            name="class_name"
            label="班级"
          >
            <Input placeholder="请输入班级" />
          </Form.Item>
          <Form.Item
            name="phone"
            label="联系方式"
          >
            <Input placeholder="请输入联系方式" />
          </Form.Item>
          <Form.Item
            name="email"
            label="邮箱"
            rules={[{ type: 'email', message: '请输入有效的邮箱地址' }]}
          >
            <Input placeholder="请输入邮箱" />
          </Form.Item>
          <Form.Item
            name="status"
            label="状态"
            initialValue="active"
          >
            <Select>
              <Option value="active">活跃</Option>
              <Option value="inactive">非活跃</Option>
            </Select>
          </Form.Item>
          <Form.Item
            name="course_ids"
            label="选课"
          >
            <Select mode="multiple" placeholder="请选择课程">
              {courses.map(course => (
                <Option key={course.id} value={course.id}>
                  {course.name}
                </Option>
              ))}
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      {/* 版本历史模态框 */}
      <Modal
        title="学生数据版本历史"
        open={versionModalVisible}
        onCancel={() => setVersionModalVisible(false)}
        width={1200}
        footer={null}
        destroyOnClose
      >
        <VersionTimeline
          onRestore={handleVersionRestore}
          onViewDetail={handleViewVersionDetail}
          showActions={true}
          limit={20}
        />
      </Modal>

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

export default StudentsPage
