import { useEffect } from 'react';
import { useLocation } from 'react-router';
import markdown from '../../../docs/METRICS.md?raw';
import { documentationScrollTarget } from '../docs/reading-position';
import DocumentationArticle from './documentation-article';

export default function MetricsSamplerGuide() {
  const { hash } = useLocation();

  useEffect(() => {
    const target = documentationScrollTarget(hash, null);
    const heading = target ? document.getElementById(target) : null;
    if (heading) heading.scrollIntoView();
    else window.scrollTo(0, 0);
  }, [hash]);

  return <DocumentationArticle title="Metrics sampler and results" markdown={markdown} />;
}
