import { useEffect, useState } from 'react';
import { Table, Button, message, Tag, Space } from 'antd';
import { EyeOutlined, DownloadOutlined, CheckOutlined, CloseOutlined } from '@ant-design/icons';
import { useParams } from 'react-router-dom';
import api from '../api/request';

const statusMap = {
  pending:  { color: 'blue',   text: '待审' },
  approved: { color: 'green',  text: '已通过' },
  rejected: { color: 'red',    text: '已拒绝' },
};

export default function Candidates() {
  const { id } = useParams();
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);

  const fetchList = () => {
    setLoading(true);
    api.get(`/positions/${id}/applications`)
      .then((res) => setData(res.data.list || []))
      .catch((e) => message.error(e.message))
      .finally(() => setLoading(false));
  };

  useEffect(() => { fetchList(); }, [id]);

  const handleViewResume = async (resumeId) => {
    try {
      const blob = await api.get(`/resumes/${resumeId}/download`, { responseType: 'blob' });
      const url = URL.createObjectURL(blob);
      const w = window.open(url, '_blank');
      if (!w) message.warning('请允许弹出窗口');
      setTimeout(() => URL.revokeObjectURL(url), 60000);
    } catch (e) {
      message.error('查看失败');
    }
  };

  const handleDownloadResume = async (resumeId, fileName) => {
    try {
      const blob = await api.get(`/resumes/${resumeId}/download`, { responseType: 'blob' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = fileName;
      a.click();
      setTimeout(() => URL.revokeObjectURL(url), 60000);
    } catch (e) {
      message.error('下载失败');
    }
  };

  const handleStatus = async (appId, status) => {
    try {
      await api.put(`/applications/${appId}/status`, { status });
      message.success(status === 'approved' ? '已通过' : '已拒绝');
      fetchList();
    } catch (e) {
      message.error(e.message);
    }
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 60 },
    { title: '候选人', dataIndex: 'candidate_name', width: 90 },
    { title: '电话', dataIndex: 'candidate_phone', width: 120 },
    {
      title: '状态', dataIndex: 'status', width: 80,
      render: (s) => { const m = statusMap[s] || { color: 'default', text: s }; return <Tag color={m.color}>{m.text}</Tag>; },
    },
    { title: '投递时间', dataIndex: 'created_at', width: 160 },
    {
      title: '操作', width: 320,
      render: (_, record) => (
        <Space>
          <Button type="link" size="small" icon={<EyeOutlined />}
            onClick={() => handleViewResume(record.resume_id)}>查看简历</Button>
          <Button type="link" size="small" icon={<DownloadOutlined />}
            onClick={() => handleDownloadResume(record.resume_id, record.resume_file_name)}>下载简历</Button>
          {record.status === 'pending' && (
            <>
              <Button type="link" size="small" icon={<CheckOutlined />} style={{ color: 'green' }}
                onClick={() => handleStatus(record.id, 'approved')}>通过</Button>
              <Button type="link" size="small" icon={<CloseOutlined />} danger
                onClick={() => handleStatus(record.id, 'rejected')}>拒绝</Button>
            </>
          )}
        </Space>
      ),
    },
  ];

  return (
    <>
      <h2>候选人台账</h2>
      <Table rowKey="id" dataSource={data} columns={columns} loading={loading} />
    </>
  );
}
