import { useEffect, useState, useRef } from 'react';
import { Input, Button, Card, message, Tag, Avatar, Typography } from 'antd';
import { SendOutlined, RobotOutlined, UserOutlined } from '@ant-design/icons';
import ReactMarkdown from 'react-markdown';
import api from '../api/request';

const { Text } = Typography;

export default function AIChat() {
  const [messages, setMessages] = useState([]);
  const [input, setInput] = useState('');
  const [streaming, setStreaming] = useState(false);
  const listRef = useRef(null);

  useEffect(() => {
    api.get('/ai/history')
      .then((res) => {
        const list = res.data.list || [];
        const msgs = [];
        list.forEach((h) => {
          msgs.push({ role: 'user', content: h.question, time: h.created_at });
          msgs.push({ role: 'ai', content: h.answer, time: h.created_at });
        });
        setMessages(msgs);
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    if (listRef.current) listRef.current.scrollTop = listRef.current.scrollHeight;
  }, [messages]);

  const handleSend = async () => {
    const text = input.trim();
    if (!text || streaming) return;
    setInput('');
    setMessages((prev) => [...prev, { role: 'user', content: text }]);
    setStreaming(true);

    try {
      const res = await fetch('/api/ai/chat', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${sessionStorage.getItem('token')}` },
        body: JSON.stringify({ question: text }),
      });

      const aiMsg = { role: 'ai', content: '' };
      setMessages((prev) => [...prev, aiMsg]);

      const reader = res.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split('\n');
        buffer = lines.pop() || '';

        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const data = line.slice(6);
            if (data === '[DONE]') continue;
            try {
              const parsed = JSON.parse(data);
              aiMsg.content += parsed.content;
              setMessages((prev) => [...prev.slice(0, -1), { ...aiMsg }]);
            } catch {}
          }
        }
      }
    } catch (e) {
      message.error('AI 请求失败');
    } finally {
      setStreaming(false);
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: 'calc(100vh - 220px)' }}>
      <div style={{ marginBottom: 12 }}>
        <Text strong style={{ fontSize: 16 }}>AI 招聘助手</Text>
        <Tag color="blue" style={{ marginLeft: 8 }}>RAG</Tag>
        <Tag color="purple">流式输出</Tag>
      </div>
      <Card ref={listRef} style={{ flex: 1, overflowY: 'auto', marginBottom: 12, background: '#fafafa', borderRadius: 12 }}>
        {messages.length === 0 && (
          <div style={{ textAlign: 'center', color: '#999', paddingTop: 60 }}>
            <RobotOutlined style={{ fontSize: 48, color: '#722ed1' }} />
            <p style={{ marginTop: 16, fontSize: 15 }}>HR 智能助手</p>
            <p><Tag>找会 Gin/gRPC 的候选人</Tag></p>
            <p><Tag>目前有多少个开放岗位</Tag></p>
            <p><Tag>匹配一份 Go 后端岗位的候选人</Tag></p>
          </div>
        )}
        {messages.map((msg, i) => (
          <div key={i} style={{ display: 'flex', marginBottom: 20, justifyContent: msg.role === 'user' ? 'flex-end' : 'flex-start' }}>
            {msg.role === 'ai' && <Avatar icon={<RobotOutlined />} style={{ background: '#722ed1', marginRight: 10, flexShrink: 0 }} />}
            <div style={{
              maxWidth: '75%', padding: '12px 18px', borderRadius: 12,
              background: msg.role === 'user' ? '#722ed1' : '#fff',
              color: msg.role === 'user' ? '#fff' : '#333',
              border: msg.role === 'ai' ? '1px solid #e8e8e8' : 'none',
              lineHeight: 1.7,
            }}>
              {msg.role === 'ai' ? (
                <div className="markdown-body"><ReactMarkdown>{msg.content || (streaming ? '思考中...' : '')}</ReactMarkdown></div>
              ) : msg.content}
            </div>
            {msg.role === 'user' && <Avatar icon={<UserOutlined />} style={{ background: '#52c41a', marginLeft: 10, flexShrink: 0 }} />}
          </div>
        ))}
      </Card>
      <div style={{ display: 'flex', gap: 8 }}>
        <Input.TextArea value={input} onChange={(e) => setInput(e.target.value)}
          onPressEnter={(e) => { e.preventDefault(); handleSend(); }}
          placeholder="输入问题，Enter 发送..." autoSize={{ minRows: 2, maxRows: 4 }} disabled={streaming} />
        <Button type="primary" icon={<SendOutlined />} onClick={handleSend} loading={streaming} style={{ height: 54, borderRadius: 8 }}>发送</Button>
      </div>
    </div>
  );
}
