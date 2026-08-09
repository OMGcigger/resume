import { useEffect, useState } from 'react';
import { Table, Tag, Button, Popconfirm, message, Empty } from 'antd';
import api from '../api/request';

const statusMap = {
  pending:  { color: 'blue',   text: '待审' },
  approved: { color: 'green',  text: '已通过' },
  rejected: { color: 'red',    text: '已拒绝' },
};

export default function MyApplications() {
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);

  const fetchList = () => {
    setLoading(true);
    api.get('/my/applications')
      .then((res) => setData(res.data.list || []))
      .catch((e) => message.error(e.message))
      .finally(() => setLoading(false));
  };

  useEffect(() => { fetchList(); }, []);

  const handleWithdraw = async (id) => {
    try {
      await api.delete(`/applications/${id}`);
      message.success('已取消投递');
      fetchList();
    } catch (e) {
      message.error(e.message);
    }
  };

  const columns = [
    { title: '岗位名称', dataIndex: 'position_title', width: 200, render: (t) => t || '-' },
    {
      title: '状态', dataIndex: 'status', width: 90,
      render: (s) => {
        const m = statusMap[s] || { color: 'default', text: s };
        return <Tag color={m.color}>{m.text}</Tag>;
      },
    },
    { title: '投递时间', dataIndex: 'created_at', width: 170 },
    {
      title: '操作', width: 100,
      render: (_, record) => (
        <Popconfirm title="确定取消投递？" onConfirm={() => handleWithdraw(record.id)} okText="确定" cancelText="取消">
          <Button type="link" danger size="small">取消投递</Button>
        </Popconfirm>
      ),
    },
  ];

  return (
    <div>
      <h3>我的投递记录</h3>
      {data.length === 0 && !loading ? (
        <Empty description="暂无投递记录，去岗位广场看看吧" />
      ) : (
        <Table rowKey="id" dataSource={data} columns={columns} loading={loading} size="middle" />
      )}
    </div>
  );
}
