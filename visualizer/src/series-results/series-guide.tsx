import guide from '../../../docs/series-results.md?raw';
import DocumentationArticle from '../components/documentation-article';

export default function SeriesGuide() {
  return <DocumentationArticle title="Comparing recorded experiment series" markdown={guide} />;
}
