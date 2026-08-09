import { useEffect, useState } from 'react';
import { Table, Button, Space, message, Tag, Popconfirm } from 'antd';
import { PlusOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import api from '../api/request';

export default function PositionList() {
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res = await api.get('/my/positions');
      setData(res.data.list || []);
    } catch (e) {
      message.error(e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchData(); }, []);

  const handleDelete = async (id) => {
    try {
      await api.delete(`/positions/${id}`);
      message.success('已下架');
      fetchData();
    } catch (e) {
      message.error(e.message);
    }
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '岗位名称', dataIndex: 'title' },
    { title: '岗位描述', dataIndex: 'description', ellipsis: true },
    { title: '要求', dataIndex: 'requirements', ellipsis: true },
    {
      title: '状态',
      dataIndex: 'status',
      width: 80,
      render: (s) => <Tag color={s === 'open' ? 'green' : 'red'}>{s === 'open' ? '开放中' : '已关闭'}</Tag>,
    },
    { title: '创建时间', dataIndex: 'created_at', width: 160 },
    {
      title: '操作',
      width: 260,
      render: (_, record) => (
        <Space>
          <Button size="small" onClick={() => navigate(`/positions/${record.id}/edit`)}>编辑</Button>
          <Button size="small" onClick={() => navigate(`/positions/${record.id}/candidates`)}>查看候选人</Button>
          <Popconfirm title="确定下架？" onConfirm={() => handleDelete(record.id)}>
            <Button size="small" danger>下架</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2>岗位管理</h2>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => navigate('/positions/new')}>发布岗位</Button>
      </div>
      <Table rowKey="id" dataSource={data} columns={columns} loading={loading} />
    </>
  );
}
