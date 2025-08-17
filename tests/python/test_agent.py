from agents.linux_agent import agent
def test_collect_metrics_returns_keys():
    m = agent.collect_metrics()
    assert 'cpu' in m and 'memory' in m
