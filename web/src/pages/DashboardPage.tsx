import React, { useCallback, useEffect, useState } from 'react';
import axios from 'axios';
import './DashboardPage.css';

interface Endpoint {
  id: string;
  service: string;
  path: string;
  method: string;
  description?: string;
}

interface Service {
  name: string;
  url: string;
  health: string;
  endpoints: Endpoint[];
  last_checked: string;
}

interface RequestHelp {
  body?: Record<string, unknown>;
  queryParams?: Record<string, string>;
  notes: string;
}

interface GatewayConfig {
  port: number;
  userMgtURL: string;
  loggerURL: string;
  templateDir: string;
  allowedOrigins: string[];
}

interface PlaygroundConfig {
  service: string;
  method: string;
  path: string;
  headers: string;
  queryParams: string;
  body: string;
}

const defaultPlaygroundConfig: PlaygroundConfig = {
  service: 'user-management',
  method: 'GET',
  path: '/api/v1/users',
  headers: '{\n  "X-Request-ID": "request-12345"\n}',
  queryParams: '{\n  "page": "1",\n  "page_size": "10"\n}',
  body: '',
};

const getRequestHelp = (service: string, endpoint: Endpoint): RequestHelp => {
  const key = `${service}:${endpoint.method}:${endpoint.path}`;
  const examples: Record<string, RequestHelp> = {
    'user-management:POST:/api/v1/auth/login': {
      body: { username: 'sushant', password: 'sush206' },
      notes: 'Enter a valid username and password. The response includes access and refresh tokens.',
    },
    'user-management:POST:/api/v1/auth/refresh': {
      body: { refresh_token: 'paste-your-refresh-token' },
      notes: 'Use the refresh token returned by a successful login.',
    },
    'user-management:GET:/api/v1/users': {
      queryParams: { page: '1', page_size: '10' },
      notes: 'Pagination is optional. Both values must be positive numbers.',
    },
    'user-management:POST:/api/v1/users': {
      body: { username: 'new-user', email: 'user@example.com', password: 'SecurePass123!', first_name: 'New', last_name: 'User' },
      notes: 'Username, email, and password are required. The signed-in user must be authorized to create users.',
    },
    'user-management:POST:/api/v1/roles': {
      body: { name: 'viewer', description: 'Can view application data' },
      notes: 'Provide a unique role name and an optional description.',
    },
    'logger-manager:POST:/api/v1/log-configs': {
      body: { service_name: 'my-service', backend: 'file', level: 'INFO', format: 'json', output_paths: ['/var/log/my-service.log'] },
      notes: 'Configure the service name, log backend, level, format, and optional output paths.',
    },
    'logger-manager:POST:/api/v1/services': {
      body: { name: 'my-service', host: 'localhost', port: 8080, log_paths: ['/var/log/my-service.log'], health_url: 'http://localhost:8080/health' },
      notes: 'Register the service address and the log paths the logger-manager can collect.',
    },
    'logger-manager:POST:/api/v1/collect': {
      body: { services: ['my-service'], compress_output: false },
      notes: 'Optionally specify services and a time range before starting a collection job.',
    },
    'logger-manager:GET:/api/v1/logs': {
      queryParams: { service_name: 'my-service', level: 'ERROR', page: '1', page_size: '50' },
      notes: 'All filters are optional. Use page and page_size to paginate results.',
    },
  };

  return examples[key] || {
    notes: endpoint.path.includes('{')
      ? 'Replace each path placeholder before running the request. Add only the fields required by the target API.'
      : 'This endpoint does not require a predefined payload. Add query parameters or a JSON body if the API requires them.',
  };
};

interface DashboardPageProps {
  token: string;
  user: any;
  onLogout: () => void;
}

export const DashboardPage: React.FC<DashboardPageProps> = ({ token, user, onLogout }) => {
  const [services, setServices] = useState<Service[]>([]);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState<'overview' | 'explorer' | 'playground' | 'templates' | 'history' | 'config'>('overview');
  const [selectedService, setSelectedService] = useState<string>('');
  const [selectedEndpoint, setSelectedEndpoint] = useState<Endpoint | null>(null);
  const [playgroundConfig, setPlaygroundConfig] = useState<PlaygroundConfig>(defaultPlaygroundConfig);
  const [templates, setTemplates] = useState<any[]>([]);
  const [gatewayConfig, setGatewayConfig] = useState<GatewayConfig | null>(null);
  const [configLoading, setConfigLoading] = useState(false);
  const [history, setHistory] = useState<any[]>([]);
  const [historyLoading, setHistoryLoading] = useState(false);

  const fetchServices = useCallback(async () => {
    try {
      const response = await axios.get('/api/v1/services', {
        headers: { Authorization: `Bearer ${token}` },
      });
      const serviceList: Service[] = response.data.services || [];
      setServices(serviceList);
      if (!selectedService && serviceList.length > 0) {
        setSelectedService(serviceList[0].name);
      }
    } catch (error) {
      console.error('Failed to fetch services:', error);
    } finally {
      setLoading(false);
    }
  }, [token, selectedService]);

  const fetchTemplates = useCallback(async () => {
    try {
      const response = await axios.get('/api/v1/templates', {
        headers: { Authorization: `Bearer ${token}` },
      });
      setTemplates(response.data.templates || []);
    } catch (error) {
      console.error('Failed to fetch templates:', error);
    }
  }, [token]);

  const fetchHistory = useCallback(async () => {
    setHistoryLoading(true);
    try {
      const response = await axios.get('/api/v1/playground/history', {
        headers: { Authorization: `Bearer ${token}` },
      });
      setHistory(response.data.history || []);
    } catch (error) {
      console.error('Failed to fetch history:', error);
    } finally {
      setHistoryLoading(false);
    }
  }, [token]);

  const fetchConfig = useCallback(async () => {
    setConfigLoading(true);
    try {
      const response = await axios.get('/api/v1/config', {
        headers: { Authorization: `Bearer ${token}` },
      });
      setGatewayConfig({
        port: response.data.port,
        userMgtURL: response.data.user_mgt_url,
        loggerURL: response.data.logger_url,
        templateDir: response.data.template_dir,
        allowedOrigins: response.data.allowed_origins || [],
      });
    } catch (error) {
      console.error('Failed to fetch gateway config:', error);
    } finally {
      setConfigLoading(false);
    }
  }, [token]);

  // eslint-disable-next-line @typescript-eslint/no-use-before-define
  useEffect(() => {
    fetchServices();
    fetchTemplates();
    fetchConfig();
  }, [fetchServices, fetchTemplates, fetchConfig]);

  // eslint-disable-next-line @typescript-eslint/no-use-before-define
  useEffect(() => {
    if (activeTab === 'history') {
      fetchHistory();
    }
  }, [activeTab, fetchHistory]);

  const handleRunEndpoint = (service: string, endpoint: Endpoint) => {
    setSelectedEndpoint(endpoint);
    setPlaygroundConfig({
      ...defaultPlaygroundConfig,
      service,
      method: endpoint.method,
      path: endpoint.path,
      queryParams: '',
      body: '',
    });
    setActiveTab('playground');
  };

  const handleUseTemplate = (template: any) => {
    setSelectedEndpoint({
      id: template.name || template.path,
      service: template.service,
      path: template.path,
      method: template.method,
      description: template.description,
    });
    setPlaygroundConfig({
      service: template.service || 'user-management',
      method: template.method || 'GET',
      path: template.path || '/api/v1/users',
      headers: defaultPlaygroundConfig.headers,
      queryParams: template.queryParams
        ? JSON.stringify(template.queryParams, null, 2)
        : template.query_params
        ? JSON.stringify(template.query_params, null, 2)
        : '',
      body: template.body ? JSON.stringify(template.body, null, 2) : '',
    });
    setActiveTab('playground');
  };

  return (
    <div className="dashboard">
      <header className="dashboard-header">
        <div className="header-left">
          <h1>API Gateway Dashboard</h1>
          <p className="user-info">Logged in as: <strong>{user?.username || 'Guest'}</strong></p>
        </div>
        <div className="header-right">
          <button className="logout-btn" onClick={onLogout}>Logout</button>
        </div>
      </header>

      <div className="dashboard-content">
        <aside className="sidebar">
          <div className="nav-section">
            <h3>Sections</h3>
            <ul>
              <li>
                <button className={activeTab === 'overview' ? 'active' : ''} onClick={() => setActiveTab('overview')}>
                  Overview
                </button>
              </li>
              <li>
                <button className={activeTab === 'explorer' ? 'active' : ''} onClick={() => setActiveTab('explorer')}>
                  API Explorer
                </button>
              </li>
              <li>
                <button className={activeTab === 'playground' ? 'active' : ''} onClick={() => setActiveTab('playground')}>
                  Playground
                </button>
              </li>
              <li>
                <button className={activeTab === 'templates' ? 'active' : ''} onClick={() => setActiveTab('templates')}>
                  Templates
                </button>
              </li>
              <li>
                <button className={activeTab === 'config' ? 'active' : ''} onClick={() => setActiveTab('config')}>
                  Config
                </button>
              </li>
              <li>
                <button className={activeTab === 'history' ? 'active' : ''} onClick={() => setActiveTab('history')}>
                  History
                </button>
              </li>
            </ul>
          </div>

          <div className="nav-section">
            <h3>Services</h3>
            <ul>
              {services.map((svc) => (
                <li key={svc.name}>
                  <button
                    className={selectedService === svc.name ? 'active' : ''}
                    onClick={() => {
                      setSelectedService(svc.name);
                      setActiveTab('explorer');
                    }}
                  >
                    {svc.name}
                    <span className={`status ${svc.health}`}></span>
                  </button>
                </li>
              ))}
            </ul>
          </div>
        </aside>

        <main className="main-content">
          <div className="tab-bar">
            {['overview', 'explorer', 'playground', 'templates', 'config', 'history'].map((tab) => (
              <button
                key={tab}
                className={`tab-button ${activeTab === tab ? 'active-tab' : ''}`}
                onClick={() => setActiveTab(tab as any)}
              >
                {tab === 'overview'
                  ? 'Overview'
                  : tab === 'explorer'
                  ? 'API Explorer'
                  : tab === 'playground'
                  ? 'Playground'
                  : tab === 'templates'
                  ? 'Templates'
                  : tab === 'config'
                  ? 'Config'
                  : 'History'}
              </button>
            ))}
          </div>

          {activeTab === 'overview' && <OverviewTab services={services} loading={loading} />}
          {activeTab === 'explorer' && (
            <ExplorerTab services={services} selectedService={selectedService} onRunEndpoint={handleRunEndpoint} />
          )}
          {activeTab === 'playground' && (
            <PlaygroundTab
              config={playgroundConfig}
              setConfig={setPlaygroundConfig}
              selectedEndpoint={selectedEndpoint}
              token={token}
            />
          )}
          {activeTab === 'templates' && <TemplatesTab token={token} templates={templates} onUseTemplate={handleUseTemplate} />}
          {activeTab === 'config' && <ConfigTab config={gatewayConfig} loading={configLoading} />}
          {activeTab === 'history' && <HistoryTab history={history} loading={historyLoading} />}
        </main>
      </div>
    </div>
  );
};

const OverviewTab: React.FC<{ services: Service[]; loading: boolean }> = ({ services, loading }) => {
  if (loading) return <div className="content-area">Loading...</div>;

  return (
    <div className="content-area">
      <div className="section-header">
        <div>
          <h2>System Overview</h2>
          <p className="section-description">Monitor service health, endpoint coverage, and API availability.</p>
        </div>
      </div>
      <div className="services-grid">
        {services.map((svc) => (
          <div key={svc.name} className="service-card">
            <h3>{svc.name}</h3>
            <p className="status-badge">Status: <strong>{svc.health}</strong></p>
            <p className="endpoint-count">Endpoints: <strong>{svc.endpoints?.length || 0}</strong></p>
            <p className="url">{svc.url}</p>
            <p className="service-last-checked">Last checked: {svc.last_checked}</p>
          </div>
        ))}
      </div>
    </div>
  );
};

const ExplorerTab: React.FC<{
  services: Service[];
  selectedService: string;
  onRunEndpoint: (service: string, endpoint: Endpoint) => void;
}> = ({ services, selectedService, onRunEndpoint }) => {
  const [endpoints, setEndpoints] = useState<Endpoint[]>([]);
  const [search, setSearch] = useState('');

  useEffect(() => {
    if (selectedService) {
      const service = services.find((s) => s.name === selectedService);
      setEndpoints(service?.endpoints || []);
    }
  }, [selectedService, services]);

  const filtered = endpoints.filter((endpoint) =>
    endpoint.path.toLowerCase().includes(search.toLowerCase()) ||
    endpoint.method.toLowerCase().includes(search.toLowerCase()) ||
    (endpoint.description || '').toLowerCase().includes(search.toLowerCase())
  );

  return (
    <div className="content-area">
      <div className="section-header">
        <div>
          <h2>API Explorer</h2>
          <p className="section-description">Browse each service’s endpoints and configure them directly in the playground.</p>
        </div>
      </div>

      <div className="search-panel">
        <input
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          placeholder="Search endpoints by path, method, or description"
        />
      </div>

      {selectedService ? (
        <div className="endpoints-list">
          {filtered.length === 0 ? (
            <p>No matching endpoints found.</p>
          ) : (
            filtered.map((ep, idx) => (
              <div key={idx} className="endpoint-item">
                <div className="endpoint-meta">
                  <span className={`method ${ep.method}`}>{ep.method}</span>
                  <span className="path">{ep.path}</span>
                </div>
                <div className="endpoint-summary">
                  <span>{ep.description || 'No description available.'}</span>
                </div>
                <button className="run-endpoint-btn" onClick={() => onRunEndpoint(selectedService, ep)}>
                  Configure
                </button>
              </div>
            ))
          )}
        </div>
      ) : (
        <p>Select a service from the sidebar to view its endpoints.</p>
      )}
    </div>
  );
};

const PlaygroundTab: React.FC<{
  config: PlaygroundConfig;
  setConfig: React.Dispatch<React.SetStateAction<PlaygroundConfig>>;
  selectedEndpoint: Endpoint | null;
  token: string;
}> = ({ config, setConfig, selectedEndpoint, token }) => {
  const [response, setResponse] = useState<any>(null);
  const [loadingRequest, setLoadingRequest] = useState(false);
  const [inputError, setInputError] = useState('');
  const [showResponse, setShowResponse] = useState(true);

  const updateConfig = (field: keyof PlaygroundConfig, value: string) => {
    setConfig((prev) => ({ ...prev, [field]: value }));
  };

  const handleExecute = async () => {
    let parsedBody: unknown;
    let parsedQueryParams: Record<string, string> | undefined;
    let parsedHeaders: Record<string, string> | undefined;

    try {
      parsedBody = config.body.trim() ? JSON.parse(config.body) : undefined;
      parsedQueryParams = config.queryParams.trim() ? JSON.parse(config.queryParams) : undefined;
      parsedHeaders = config.headers.trim() ? JSON.parse(config.headers) : undefined;
    } catch {
      setInputError('Body, headers, and query parameters must be valid JSON.');
      return;
    }

    setInputError('');
    setLoadingRequest(true);

    try {
      const res = await axios.post(
        '/api/v1/playground/request',
        {
          service: config.service,
          method: config.method,
          path: config.path,
          headers: parsedHeaders,
          query_params: parsedQueryParams,
          body: parsedBody,
        },
        { headers: { Authorization: `Bearer ${token}` } }
      );
      setResponse(res.data);
    } catch (error: any) {
      setResponse({ error: error.message, status: error.response?.status, data: error.response?.data });
    } finally {
      setLoadingRequest(false);
    }
  };

  const help = selectedEndpoint ? getRequestHelp(selectedEndpoint.service, selectedEndpoint) : null;

  return (
    <div className="content-area">
      <div className="section-header">
        <div>
          <h2>Playground</h2>
          <p className="section-description">Configure request headers, query params, and request body. Then execute calls directly.</p>
        </div>
        <div className="section-actions">
          <button className="secondary-btn" onClick={() => {
            setConfig(defaultPlaygroundConfig);
            setResponse(null);
            setInputError('');
          }}>
            Reset form
          </button>
        </div>
      </div>

      <div className="playground">
        <div className="playground-left">
          <div className="form-grid">
            <div className="form-group">
              <label>Service</label>
              <select value={config.service} onChange={(e) => updateConfig('service', e.target.value)}>
                <option value="user-management">user-management</option>
                <option value="logger-manager">logger-manager</option>
              </select>
            </div>

            <div className="form-group">
              <label>Method</label>
              <select value={config.method} onChange={(e) => updateConfig('method', e.target.value)}>
                {['GET', 'POST', 'PUT', 'DELETE', 'PATCH'].map((m) => (
                  <option key={m} value={m}>{m}</option>
                ))}
              </select>
            </div>

            <div className="form-group full-width">
              <label>Path</label>
              <input value={config.path} onChange={(e) => updateConfig('path', e.target.value)} placeholder="/api/v1/users" />
              {config.path.includes('{') && <small>Replace path placeholders such as <code>{'{id}'}</code> before executing.</small>}
            </div>

            <div className="form-group full-width">
              <label>Headers (JSON)</label>
              <textarea value={config.headers} onChange={(e) => updateConfig('headers', e.target.value)} placeholder='{"X-Request-ID":"request-123"}' />
            </div>

            <div className="form-group full-width">
              <label>Query Parameters (JSON)</label>
              <textarea value={config.queryParams} onChange={(e) => updateConfig('queryParams', e.target.value)} placeholder='{"page":"1","page_size":"10"}' />
            </div>

            <div className="form-group full-width">
              <label>Body (JSON)</label>
              <textarea value={config.body} onChange={(e) => updateConfig('body', e.target.value)} placeholder='{"username":"john"}' />
            </div>
          </div>

          {inputError && <div className="error-message">{inputError}</div>}

          <button className="primary-btn" onClick={handleExecute} disabled={loadingRequest}>
            {loadingRequest ? 'Executing...' : 'Execute request'}
          </button>

          {help && (
            <section className="request-help">
              <div className="request-help-heading">
                <h3>Request guidance</h3>
                <button onClick={() => {
                  if (help.body) updateConfig('body', JSON.stringify(help.body, null, 2));
                  if (help.queryParams) updateConfig('queryParams', JSON.stringify(help.queryParams, null, 2));
                }}>
                  Apply example
                </button>
              </div>
              <p>{help.notes}</p>
              {help.queryParams && (
                <>
                  <h4>Query parameters</h4>
                  <pre>{JSON.stringify(help.queryParams, null, 2)}</pre>
                </>
              )}
              {help.body && (
                <>
                  <h4>Body</h4>
                  <pre>{JSON.stringify(help.body, null, 2)}</pre>
                </>
              )}
            </section>
          )}
        </div>

        <div className="playground-right">
          <div className="request-summary">
            <h3>Request preview</h3>
            <div className="request-detail"><strong>Service:</strong> {config.service}</div>
            <div className="request-detail"><strong>Method:</strong> {config.method}</div>
            <div className="request-detail"><strong>Path:</strong> {config.path}</div>
            <div className="request-detail"><strong>Headers:</strong></div>
            <pre>{config.headers}</pre>
            <div className="request-detail"><strong>Query Params:</strong></div>
            <pre>{config.queryParams || '{}'}</pre>
            <div className="request-detail"><strong>Body:</strong></div>
            <pre>{config.body || '{}'}</pre>
          </div>

          <div className="response-area">
            <div className="response-header">
              <h3>Response</h3>
              <button className="secondary-btn" onClick={() => setShowResponse((prev) => !prev)}>
                {showResponse ? 'Hide' : 'Show'} response
              </button>
            </div>
            {showResponse ? (
              response ? <pre>{JSON.stringify(response, null, 2)}</pre> : <p>Execute a request to see response details here.</p>
            ) : (
              <p className="response-collapsed">Response panel collapsed. Reopen to inspect the results.</p>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};

const TemplatesTab: React.FC<{ token: string; templates: any[]; onUseTemplate: (template: any) => void }> = ({ templates, onUseTemplate }) => {
  return (
    <div className="content-area">
      <div className="section-header">
        <div>
          <h2>Templates</h2>
          <p className="section-description">Reusable request templates for common API workflows.</p>
        </div>
      </div>

      <div className="templates-grid">
        {templates.map((tmpl: any) => (
          <div key={tmpl.name} className="template-card">
            <h3>{tmpl.name}</h3>
            <p>{tmpl.description}</p>
            <p className="template-details">{tmpl.method} {tmpl.path}</p>
            <button onClick={() => onUseTemplate(tmpl)}>Use template</button>
          </div>
        ))}
      </div>
    </div>
  );
};

const ConfigTab: React.FC<{ config: GatewayConfig | null; loading: boolean }> = ({ config, loading }) => {
  return (
    <div className="content-area">
      <div className="section-header">
        <div>
          <h2>Gateway Configuration</h2>
          <p className="section-description">View the gateway runtime settings and template source directory.</p>
        </div>
      </div>
      {loading ? (
        <div>Loading configuration...</div>
      ) : !config ? (
        <p>Configuration is unavailable. Check the gateway server logs or environment settings.</p>
      ) : (
        <div className="config-grid">
          <div className="config-card">
            <h3>Gateway settings</h3>
            <div className="config-item"><strong>Port:</strong> {config.port}</div>
            <div className="config-item"><strong>User management URL:</strong> {config.userMgtURL}</div>
            <div className="config-item"><strong>Logger manager URL:</strong> {config.loggerURL}</div>
            <div className="config-item"><strong>Template directory:</strong> {config.templateDir}</div>
          </div>
          <div className="config-card">
            <h3>Allowed origins</h3>
            <div className="config-item">
              {config.allowedOrigins.length === 0 ? (
                <p>No configured allowed origins.</p>
              ) : (
                <ul>
                  {config.allowedOrigins.map((origin) => (
                    <li key={origin}>{origin}</li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

const HistoryTab: React.FC<{ history: any[]; loading: boolean }> = ({ history, loading }) => {
  return (
    <div className="content-area">
      <div className="section-header">
        <div>
          <h2>History</h2>
          <p className="section-description">Review executed requests and their responses.</p>
        </div>
      </div>
      {loading ? (
        <div>Loading history...</div>
      ) : history.length === 0 ? (
        <p>No history available yet. Execute calls from the playground to populate history.</p>
      ) : (
        <div className="history-table">
          <div className="history-row history-header">
            <div>ID</div>
            <div>Service</div>
            <div>Method</div>
            <div>Path</div>
            <div>Status</div>
            <div>Duration</div>
          </div>
          {history.map((entry) => (
            <div key={entry.id} className="history-row">
              <div>{entry.id}</div>
              <div>{entry.request.service}</div>
              <div>{entry.request.method}</div>
              <div>{entry.request.path}</div>
              <div>{entry.response?.status_code || '–'}</div>
              <div>{entry.response?.duration || '–'}</div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
};
