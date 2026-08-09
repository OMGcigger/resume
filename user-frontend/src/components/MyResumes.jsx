import { useEffect, useState } from 'react';
import { Upload, Button, List, message, Tag, Popconfirm } from 'antd';
import { UploadOutlined, DeleteOutlined, EyeOutlined, DownloadOutlined } from '@ant-design/icons';
import api from '../api/request';

export default function MyResumes() {
  const [list, setList] = useState([]);
  const [loading, setLoading] = useState(false);

  const fetchList = () => {
    api.get('/my/resumes').then((res) => setList(res.data.list || [])).catch(() => {});
  };

  useEffect(() => { fetchList(); }, []);

  const handleUpload = async (file) => {
    const formData = new FormData();
    formData.append('file', file);
    setLoading(true);
    try {
      await api.post('/resumes', formData, { headers: { 'Content-Type': 'multipart/form-data' } });
      message.success('上传成功');
      fetchList();
    } catch (e) {
      message.error(e.message);
    } finally {
      setLoading(false);
    }
    return false;
  };

  const handleView = async (id) => {
    try {
      const blob = await api.get(`/resumes/${id}/download`, { responseType: 'blob' });
      const url = URL.createObjectURL(blob);
      const w = window.open(url, '_blank');
      if (!w) message.warning('请允许弹出窗口');
      setTimeout(() => URL.revokeObjectURL(url), 60000);
    } catch (e) {
      message.error('查看失败');
    }
  };

  const handleDownload = async (item) => {
    try {
      const blob = await api.get(`/resumes/${item.id}/download`, { responseType: 'blob' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = item.file_name;
      a.click();
      setTimeout(() => URL.revokeObjectURL(url), 60000);
    } catch (e) {
      message.error('下载失败');
    }
  };

  const handleDelete = async (id) => {
    try {
      await api.delete(`/resumes/${id}`);
      message.success('已删除');
      fetchList();
    } catch (e) {
      message.error(e.message);
    }
  };

  return (
    <div>
      <Upload accept=".pdf,.doc,.docx" beforeUpload={handleUpload} showUploadList={false}>
        <Button icon={<UploadOutlined />} loading={loading}>上传简历 (PDF/DOC/DOCX)</Button>
      </Upload>
      <List
        style={{ marginTop: 16 }}
        dataSource={list}
        renderItem={(item) => (
          <List.Item
            actions={[
              <Button type="link" icon={<EyeOutlined />} size="small" onClick={() => handleView(item.id)}>查看</Button>,
              <Button type="link" icon={<DownloadOutlined />} size="small" onClick={() => handleDownload(item)}>下载</Button>,
              <Popconfirm
                title="确定删除该简历？"
                onConfirm={() => handleDelete(item.id)}
                okText="确定"
                cancelText="取消"
              >
                <Button type="link" danger icon={<DeleteOutlined />} size="small">删除</Button>
              </Popconfirm>,
            ]}
          >
            {item.file_name}
            <Tag color="blue">{item.file_type}</Tag>
            <span style={{ color: '#999', fontSize: 12 }}>{item.created_at}</span>
          </List.Item>
        )}
      />
    </div>
  );
}
