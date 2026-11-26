import guide from '../../../docs/SERIES_RESULTS.md?raw';
import DocumentationArticle from '../components/DocumentationArticle';

export default function SeriesGuide() {
  return <DocumentationArticle title="Comparing recorded experiment series" markdown={guide} />;
}
