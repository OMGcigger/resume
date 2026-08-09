import { useEffect, useState } from 'react';
import { Button, Form, Input, Select, message } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import api from '../api/request';

export default function PositionForm() {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();
  const { id } = useParams();
  const isEdit = !!id;

  useEffect(() => {
    if (isEdit) {
      api.get(`/positions/${id}`).then((res) => {
        form.setFieldsValue(res.data);
      }).catch((e) => message.error(e.message));
    }
  }, [id]);

  const onFinish = async (values) => {
    setLoading(true);
    try {
      if (isEdit) {
        values.position_id = Number(id);
        await api.put(`/positions/${id}`, values);
        message.success('更新成功');
      } else {
        await api.post('/positions', values);
        message.success('发布成功');
      }
      navigate('/');
    } catch (e) {
      message.error(e.message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <>
      <h2>{isEdit ? '编辑岗位' : '发布新岗位'}</h2>
      <Form form={form} layout="vertical" onFinish={onFinish} style={{ maxWidth: 600 }}>
        <Form.Item name="title" label="岗位名称" rules={[{ required: true }]}>
          <Input placeholder="例：高级 Golang 开发工程师" />
        </Form.Item>
        <Form.Item name="description" label="岗位描述">
          <Input.TextArea rows={4} placeholder="岗位职责、工作内容..." />
        </Form.Item>
        <Form.Item name="requirements" label="任职要求">
          <Input.TextArea rows={4} placeholder="技能要求、经验要求..." />
        </Form.Item>
        {isEdit && (
          <Form.Item name="status" label="状态">
            <Select>
              <Select.Option value="open">开放中</Select.Option>
              <Select.Option value="closed">已关闭</Select.Option>
            </Select>
          </Form.Item>
        )}
        <Form.Item>
          <Button type="primary" htmlType="submit" loading={loading}>
            {isEdit ? '保存修改' : '发布'}
          </Button>
          <Button style={{ marginLeft: 8 }} onClick={() => navigate('/')}>取消</Button>
        </Form.Item>
      </Form>
    </>
  );
}
