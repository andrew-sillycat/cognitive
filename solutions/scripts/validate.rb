#!/usr/bin/env ruby

require "date"
require "csv"
require "digest"
require "json"
require "open3"
require "pathname"
require "yaml"
require "tmpdir"

ROOT = Pathname.new(__dir__).parent.expand_path
# A clean checkout contains sanitized examples only. Default to full validation.
PORTABLE = !!ARGV.delete("--portable")
abort "usage: ruby scripts/validate.rb [--portable]" unless ARGV.empty?
SOLUTION_SCHEMA = JSON.parse((ROOT / "schemas/solution.schema.json").read)

def load_yaml(path)
  YAML.safe_load(path.read, permitted_classes: [Date, Time], aliases: false, filename: path.to_s)
rescue Psych::SyntaxError => e
  raise "#{path}: invalid YAML: #{e.message}"
end

def assert(condition, message)
  raise message unless condition
end

def string_keys(hash)
  hash.is_a?(Hash) ? hash.keys.map(&:to_s) : []
end

def validate_manifest_shape(path, manifest)
  required = SOLUTION_SCHEMA.fetch("required")
  missing = required - string_keys(manifest)
  assert(missing.empty?, "#{path}: missing keys #{missing.join(', ')}")
  assert(manifest["api_version"] == "cognitive.io/v1alpha1", "#{path}: unsupported api_version")
  assert(manifest["kind"] == "Solution", "#{path}: kind must be Solution")

  metadata = manifest.fetch("metadata")
  %w[id name version status].each do |key|
    assert(metadata[key] && !metadata[key].to_s.empty?, "#{path}: metadata.#{key} is required")
  end
  assert(metadata["id"].match?(/\A[a-z0-9]+(?:-[a-z0-9]+)*\z/), "#{path}: invalid metadata.id")
  assert(metadata["version"].match?(/\A[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?\z/), "#{path}: invalid metadata.version")
  assert(%w[draft preview stable deprecated].include?(metadata["status"]), "#{path}: invalid metadata.status")

  spec = manifest.fetch("spec")
  assert(spec.dig("compatibility", "platform"), "#{path}: spec.compatibility.platform is required")
  domains = spec["domains"]
  assert(domains.is_a?(Array) && !domains.empty?, "#{path}: at least one domain is required")
  domains.each do |domain|
    assert(domain["ref"].to_s.start_with?("domain://"), "#{path}: invalid domain ref")
    assert(domain["version"], "#{path}: domain version is required")
  end
end

def validate_local_paths(solution_dir, manifest)
  path_groups = %w[procedures orchestrations pipelines mappings policies views journeys context_blocks datasets evidence data_sources tool_contracts]
  components = manifest.dig("spec", "components") || {}
  paths = path_groups.flat_map { |group| components[group] || [] }
  paths.concat(manifest.dig("spec", "activation", "health_checks") || [])
  paths.concat(manifest.dig("spec", "tests") || [])

  paths.each do |relative|
    assert(!Pathname.new(relative).absolute?, "#{solution_dir}: absolute path is forbidden: #{relative}")
    assert(!relative.split("/").include?(".."), "#{solution_dir}: parent traversal is forbidden: #{relative}")
    assert((solution_dir / relative).file?, "#{solution_dir}: missing referenced file #{relative}")
  end
end

def domain_release_digest(source, release)
  included = (release.dig("spec", "includes") || []).map { |relative| (source.dirname / relative).cleanpath }
  files = ([source] + included).sort_by(&:to_s)
  digest = Digest::SHA256.new
  files.each do |path|
    digest << path.relative_path_from(source.dirname).to_s << "\0"
    digest << path.read << "\0"
  end
  "sha256:#{digest.hexdigest}"
end

def validate_lock(solution_dir, manifest)
  lock_path = solution_dir / "domains.lock.yaml"
  assert(lock_path.file?, "#{solution_dir}: domains.lock.yaml is required")
  lock = load_yaml(lock_path)
  assert(lock.dig("metadata", "solution") == manifest.dig("metadata", "id"), "#{lock_path}: solution id mismatch")
  assert(lock.dig("metadata", "solution_version") == manifest.dig("metadata", "version"), "#{lock_path}: solution version mismatch")

  locked_domains = lock.dig("resolved", "domains") || []
  manifest.fetch("spec").fetch("domains").each do |domain|
    locked = locked_domains.find { |entry| entry["ref"] == domain["ref"] && entry["version"] == domain["version"] }
    assert(locked, "#{lock_path}: unresolved domain #{domain['ref']}@#{domain['version']}")
    source = (solution_dir / locked.fetch("source")).cleanpath
    assert(source.file?, "#{lock_path}: missing domain release #{source}")
    release = load_yaml(source)
    digest = domain_release_digest(source, release)
    assert(locked["digest"] == digest, "#{lock_path}: digest mismatch for #{domain['ref']}; expected #{digest}")

    (release.dig("spec", "includes") || []).each do |relative|
      included = (source.dirname / relative).cleanpath
      assert(included.file?, "#{source}: missing included asset #{relative}")
    end
  end

  components = manifest.dig("spec", "components") || {}
  %w[capabilities skills mcps tools].each do |group|
    declared = (components[group] || []).map { |entry| [entry["ref"], entry["version"].to_s] }.sort
    resolved = (lock.dig("resolved", group) || []).map { |entry| [entry["ref"], entry["version"].to_s] }.sort
    assert(declared == resolved, "#{lock_path}: #{group} lock mismatch; declared #{declared.inspect}, resolved #{resolved.inspect}")

    (lock.dig("resolved", group) || []).each do |entry|
      source_ref = entry["source"]
      next if source_ref.nil? || source_ref.start_with?("registry://")
      source = (solution_dir / source_ref).cleanpath
      assert(source.file?, "#{lock_path}: missing #{group} source #{source_ref}")
    end
  end
end

def validate_runtime_projection(solution_dir, manifest)
  lock = load_yaml(solution_dir / "domains.lock.yaml")
  locked_domains = lock.dig("resolved", "domains") || []

  manifest.fetch("spec").fetch("domains").each do |declared_domain|
    locked = locked_domains.find do |entry|
      entry["ref"] == declared_domain["ref"] && entry["version"] == declared_domain["version"]
    end
    next unless locked

    release_path = (solution_dir / locked.fetch("source")).cleanpath
    release = load_yaml(release_path)
    assets = (release.dig("spec", "includes") || []).map do |relative|
      path = (release_path.dirname / relative).cleanpath
      [path, load_yaml(path)]
    end

    projections = assets.select { |_path, asset| asset["kind"] == "OntologyProjection" }
    assert(projections.length == 1, "#{release_path}: exactly one OntologyProjection is required")
    projection_path, projection = projections.first

    object_definitions = assets
      .select { |_path, asset| asset["kind"] == "ObjectCatalog" }
      .flat_map { |path, asset| (asset.dig("spec", "definitions") || []).map { |definition| [path, definition] } }
    object_ids = object_definitions.map { |_path, definition| definition["id"] }
    assert(object_ids.compact.uniq.length == object_definitions.length, "#{release_path}: object ids must be present and unique")

    object_definitions.each do |path, definition|
      attributes = (definition["attributes"] || []).to_h { |attribute| [attribute["name"], attribute] }
      missing_identity = (definition["identity"] || []) - attributes.keys
      assert(missing_identity.empty?, "#{path}: #{definition['id']} identity fields are not declared attributes: #{missing_identity.join(', ')}")

      attributes.each_value do |attribute|
        type = attribute["type"].to_s
        match = type.match(/(?:^|:)ref:([a-z0-9-]+)/)
        next unless match
        target = match[1]
        next if %w[logic policy].include?(target)
        assert(object_ids.include?(target), "#{path}: #{definition['id']}.#{attribute['name']} references unknown object #{target}")
      end
    end

    relation_definitions = assets
      .select { |_path, asset| asset["kind"] == "RelationCatalog" }
      .flat_map { |path, asset| (asset.dig("spec", "definitions") || []).map { |definition| [path, definition] } }
    relation_ids = relation_definitions.map { |_path, definition| definition["id"] }
    assert(relation_ids.compact.uniq.length == relation_definitions.length, "#{release_path}: relation ids must be present and unique")
    cardinalities = %w[1:1 1:N N:1 M:N N:M 1:M M:1 one_to_one one_to_many many_to_one many_to_many]
    relation_definitions.each do |path, definition|
      id = definition["id"]
      %w[id name forward_label reverse_label].each do |field|
        value = definition[field]
        assert(value.is_a?(String) && !value.strip.empty?, "#{path}: relation #{id} requires #{field}")
      end
      assert(cardinalities.include?(definition["cardinality"]), "#{path}: relation #{id} has missing or invalid cardinality")
      assert(%w[directed undirected bidirectional].include?(definition["direction"]), "#{path}: relation #{id} has missing or invalid direction")
      assert(object_ids.include?(definition["from"]), "#{path}: relation #{definition['id']} has unknown from #{definition['from']}")
      assert(object_ids.include?(definition["to"]), "#{path}: relation #{definition['id']} has unknown to #{definition['to']}")
    end

    projection_spec = projection.fetch("spec")
    object_bindings = (projection_spec["object_bindings"] || []).to_h { |binding| [binding["id"], binding] }
    unknown_object_bindings = object_bindings.keys - object_ids
    assert(unknown_object_bindings.empty?, "#{projection_path}: unknown object bindings #{unknown_object_bindings.join(', ')}")
    object_bindings.each do |object_id, binding|
      definition = object_definitions.find { |_path, item| item["id"] == object_id }&.last
      attribute_names = (definition["attributes"] || []).map { |attribute| attribute["name"] }
      primary_display = binding["primary_display"]
      assert(primary_display.nil? || attribute_names.include?(primary_display), "#{projection_path}: #{object_id} primary_display #{primary_display} is not an attribute")
      unknown_semantics = (binding["semantic_properties"] || []) - attribute_names
      assert(unknown_semantics.empty?, "#{projection_path}: #{object_id} semantic_properties are unknown: #{unknown_semantics.join(', ')}")
    end

    logic_ids = assets
      .select { |_path, asset| asset["kind"] == "LogicCatalog" }
      .flat_map { |_path, asset| asset.dig("spec", "definitions") || [] }
      .map { |definition| definition["id"] }
    logic_bindings = (projection_spec["logic_bindings"] || []).to_h { |binding| [binding["id"], binding] }
    assert(logic_ids.sort == logic_bindings.keys.sort, "#{projection_path}: every Logic must have exactly one runtime binding")
    logic_bindings.each do |logic_id, binding|
      %w[applies_to logic_type intent resolution].each do |field|
        assert(binding[field] && !binding[field].to_s.empty?, "#{projection_path}: logic #{logic_id} binding requires #{field}")
      end
      assert(object_ids.include?(binding["applies_to"]), "#{projection_path}: logic #{logic_id} applies_to unknown object #{binding['applies_to']}")
    end

    action_ids = assets
      .select { |_path, asset| asset["kind"] == "ActionCatalog" }
      .flat_map { |_path, asset| asset.dig("spec", "definitions") || [] }
      .map { |definition| definition["id"] }
    action_bindings = (projection_spec["action_bindings"] || []).to_h { |binding| [binding["id"], binding] }
    assert(action_ids.sort == action_bindings.keys.sort, "#{projection_path}: every Action must have exactly one runtime binding")
    action_bindings.each do |action_id, binding|
      assert(object_ids.include?(binding["target_entity"]), "#{projection_path}: action #{action_id} targets unknown object #{binding['target_entity']}")
      assert(binding["runtime_owner"] && !binding["runtime_owner"].empty?, "#{projection_path}: action #{action_id} requires runtime_owner")
    end
  end
end

def validate_indicator_set(path)
  indicator_set = load_yaml(path)
  indicators = indicator_set.dig("spec", "indicators") || []
  expected = indicator_set.dig("spec", "expected_indicator_count")
  codes = indicators.map { |item| item["code"] }
  assert(indicators.length == expected, "#{path}: expected #{expected} indicators, found #{indicators.length}")
  assert(codes.compact.uniq.length == indicators.length, "#{path}: indicator codes must be unique")
end

def validate_year_editions(path)
  catalog = load_yaml(path)
  editions = catalog.dig("spec", "editions") || []
  years = editions.map { |edition| edition["analysis_year"] }
  counts = editions.map { |edition| edition["expected_indicator_count"] }
  assert(years == [2021, 2022, 2023, 2024, 2025, 2026], "#{path}: unexpected year timeline #{years.inspect}")
  assert(counts == [40, 41, 41, 39, 39, 39], "#{path}: unexpected indicator timeline #{counts.inspect}")

  edition_2025 = editions.find { |edition| edition["analysis_year"] == 2025 }
  revisions = edition_2025["revisions"] || []
  assert(revisions.map { |revision| revision["revision"] } == ["2025.1", "2025.2"], "#{path}: 2025 revisions are incomplete")
end

def validate_indicator_set_refs(solution_dir)
  catalog = load_yaml(solution_dir / "mappings/year-editions.yaml")
  observations = load_yaml(solution_dir / "mappings/historical-indicator-sets.yaml")
  available = (observations.dig("spec", "sets") || []).map { |set| set["ref"] }
  available << "indicator-set://economic-monitoring/standard-2025-39@1.0.0"

  editions = catalog.dig("spec", "editions") || []
  refs = editions.flat_map do |edition|
    [edition["indicator_set_ref"], *(edition["revisions"] || []).map { |revision| revision["indicator_set_ref"] }]
  end.compact.uniq
  missing = refs - available
  assert(missing.empty?, "#{solution_dir}: unresolved indicator set refs #{missing.join(', ')}")
end

def validate_suite(solution_dir)
  suite_path = solution_dir / "tests/suite.yaml"
  suite = load_yaml(suite_path)
  cases = suite.dig("spec", "cases") || []
  assert(cases.length >= 5, "#{suite_path}: at least five persuasive samples are required")

  (suite.dig("spec", "tracked_extractions") || []).each do |relative|
    next if PORTABLE && relative.start_with?("../samples/extracted/runs/", "../samples/extracted/analysis/")
    tracked_path = (suite_path.dirname / relative).cleanpath
    assert(tracked_path.file?, "#{suite_path}: missing tracked extraction #{relative}")
  end

  (suite.dig("spec", "acceptance_records") || []).each do |relative|
    record_path = (suite_path.dirname / relative).cleanpath
    assert(record_path.file?, "#{suite_path}: missing acceptance record #{relative}")
    record = load_yaml(record_path)
    assert(record["kind"] == "SolutionAcceptanceRecord", "#{record_path}: invalid acceptance record kind")
    assert(record.dig("metadata", "status") == "passed", "#{record_path}: acceptance record is not passed")
    assert(record.dig("spec", "source", "classification") == "restricted_local", "#{record_path}: real source must remain restricted_local")
    candidate_counts = record.dig("spec", "observations", "candidates") || {}
    target_total = candidate_counts.reject { |target, _count| target == "total" }.values.sum(&:to_i)
    assert(target_total == candidate_counts["total"].to_i, "#{record_path}: candidate target counts do not close")
    review = record.dig("spec", "review") || {}
    assert(review["confirmed"].to_i + review["rejected"].to_i + review["pending"].to_i == candidate_counts["total"].to_i, "#{record_path}: review counts do not close")
    assert(review["pending"].to_i.zero? && review["selection_digest"].to_s.start_with?("sha256:"), "#{record_path}: review selection is not locked")
    write = record.dig("spec", "write_result") || {}
    assert(write["status"] == "succeeded" && write["receipt_count"].to_i == review["confirmed"].to_i, "#{record_path}: write receipts do not match confirmed selection")
  end

  cases.each do |test_case|
    input_path = suite_path.dirname / test_case.fetch("input")
    expected_path = suite_path.dirname / test_case.fetch("expected")
    assert(input_path.file?, "#{suite_path}: missing sample #{test_case['input']}")
    assert(expected_path.file?, "#{suite_path}: missing golden #{test_case['expected']}")
    sample = load_yaml(input_path)
    classification = sample.dig("metadata", "data_classification")
    assert(%w[synthetic sanitized sanitized_structure].include?(classification), "#{input_path}: unsafe or missing data_classification")
  end

  contribution_case = cases.find { |test_case| test_case["id"] == "contribution-ranking" }
  sample = load_yaml(suite_path.dirname / contribution_case.fetch("input"))
  expected = load_yaml(suite_path.dirname / contribution_case.fetch("expected"))
  expected_by_id = expected.dig("spec", "results").to_h { |result| [result["id"], result] }
  sample.dig("spec", "candidates").each do |candidate|
    delta = candidate["current_growth_rate"].to_f - candidate["baseline_growth_rate"].to_f
    contribution = delta * candidate["pulling_coefficient"].to_f
    golden = expected_by_id.fetch(candidate["id"])
    assert((delta - golden["growth_delta_pp"].to_f).abs < 1e-9, "#{suite_path}: delta mismatch for #{candidate['id']}")
    assert((contribution - golden["contribution_value"].to_f).abs < 1e-9, "#{suite_path}: contribution mismatch for #{candidate['id']}")
  end
end

def collect_strings(value, output = [])
  case value
  when Hash
    value.each_value { |child| collect_strings(child, output) }
  when Array
    value.each { |child| collect_strings(child, output) }
  when String
    output << value
  end
  output
end

def declared_refs(manifest, group)
  (manifest.dig("spec", "components", group) || []).to_h do |entry|
    [entry.fetch("ref"), entry.fetch("version").to_s]
  end
end

def validate_tool_contracts(solution_dir, manifest)
  contract_paths = manifest.dig("spec", "components", "tool_contracts") || []
  definitions = contract_paths.flat_map do |relative|
    path = solution_dir / relative
    catalog = load_yaml(path)
    assert(catalog["kind"] == "ToolContractCatalog", "#{path}: kind must be ToolContractCatalog")
    (catalog.dig("spec", "definitions") || []).map { |definition| [path, definition] }
  end

  contract_refs = {}
  definitions.each do |path, definition|
    ref = definition.fetch("ref")
    version = definition.fetch("version").to_s
    assert(ref == "tool://#{definition.fetch('id')}", "#{path}: tool id/ref mismatch for #{ref}")
    assert(!contract_refs.key?(ref), "#{path}: duplicate tool contract #{ref}")
    contract_refs[ref] = version

    adapter = definition["development_adapter"]
    if adapter
      entrypoint = (path.dirname / adapter.fetch("entrypoint")).cleanpath
      assert(entrypoint.to_s.start_with?(ROOT.to_s + File::SEPARATOR), "#{path}: development adapter escapes repository")
      assert(entrypoint.file?, "#{path}: missing development adapter #{adapter['entrypoint']}")
      assert(adapter.fetch("scope").include?("sample") || adapter.fetch("scope").include?("regression"), "#{path}: development adapter must be sample/regression scoped")
    end

    local_adapter = definition["local_adapter"]
    if local_adapter
      entrypoint = (path.dirname / local_adapter.fetch("entrypoint")).cleanpath
      workspace_root = ROOT.parent
      assert(entrypoint.to_s.start_with?(workspace_root.to_s + File::SEPARATOR), "#{path}: local adapter escapes workspace")
      assert(entrypoint.file? && entrypoint.executable?, "#{path}: missing executable local adapter #{local_adapter['entrypoint']}")
      assert(definition.dig("security", "authoritative_write") == "forbidden", "#{path}: local extractor must forbid authoritative write")
    end
  end

  declared = declared_refs(manifest, "tools")
  assert(declared == contract_refs, "#{solution_dir}: tool declarations and contracts differ")
end

def validate_orchestrations(solution_dir, manifest)
  declared_tools = declared_refs(manifest, "tools")
  orchestration_paths = manifest.dig("spec", "components", "orchestrations") || []
  assert(!orchestration_paths.empty?, "#{solution_dir}: at least one business orchestration is required")

  orchestration_paths.each do |relative|
    path = solution_dir / relative
    orchestration = load_yaml(path)
    assert(orchestration["kind"] == "BusinessOrchestrationDefinition", "#{path}: invalid orchestration kind")
    steps = orchestration.dig("spec", "steps") || []
    ids = steps.map { |step| step["id"] }
    assert(ids.compact.uniq.length == steps.length, "#{path}: orchestration step ids must be unique")

    tool_refs = collect_strings(orchestration).select { |value| value.start_with?("tool://") }
    tool_refs.each do |versioned_ref|
      ref, version = versioned_ref.split("@", 2)
      assert(declared_tools[ref] == version, "#{path}: undeclared or mismatched tool #{versioned_ref}")
    end

    steps.each do |step|
      uses = step["uses"]
      [*uses].select { |value| value.is_a?(String) && (value.start_with?("pipelines/") || value.start_with?("procedures/")) }.each do |component_path|
        assert((solution_dir / component_path).file?, "#{path}: missing component #{component_path}")
      end
    end

    case orchestration.dig("spec", "pattern")
    when "historical_backfill"
      materialize = ids.index("materialize-period-tasks")
      run_period = ids.index("run-next-period")
      period_review = ids.index("review-each-period")
      period_write = ids.index("commit-period-write")
      advance = ids.index("advance-next-period")
      assert([materialize, run_period, period_review, period_write, advance].none?(&:nil?), "#{path}: historical backfill lifecycle is incomplete")
      assert(materialize < run_period && run_period < period_review && period_review < period_write && period_write < advance, "#{path}: historical backfill gates are out of order")
      assert(orchestration.dig("spec", "iteration", "max_in_flight").to_i == 1, "#{path}: historical backfill must serialize period review")
      assert(orchestration.dig("spec", "governance", "review_isolation") == "per_period", "#{path}: historical backfill must isolate review per period")
    else
      fact_review = ids.index("review-fact-candidates")
      fact_write = ids.index("commit-approved-facts")
      report_review = ids.index("review-report")
      report_publish = ids.index("publish-report")
      assert(fact_review && fact_write && fact_review < fact_write, "#{path}: fact review must precede fact write")
      assert(report_review && report_publish && report_review < report_publish, "#{path}: report review must precede report publish")
    end
    assert(orchestration.dig("spec", "governance", "model_direct_authoritative_write") == "forbidden", "#{path}: direct model write must be forbidden")
  end

  pipeline_paths = manifest.dig("spec", "components", "pipelines") || []
  pipeline_paths.each do |relative|
    path = solution_dir / relative
    pipeline = load_yaml(path)
    operators = pipeline.dig("spec", "operators") || []
    forbidden_types = operators.select { |operator| %w[human_gate action].include?(operator["type"]) }
    assert(forbidden_types.empty?, "#{path}: data pipeline contains business/human operators #{forbidden_types.map { |item| item['id'] }.join(', ')}")
    action_refs = collect_strings(pipeline).select { |value| value.start_with?("action://") }
    assert(action_refs.empty?, "#{path}: data pipeline must not invoke Actions")

    runtime = pipeline.dig("spec", "runtime_definition")
    next unless runtime
    assert(runtime["api_version"] == "cognitive.pipeline/v1" && runtime["kind"] == "PipelineDefinition", "#{path}: invalid runtime_definition header")
    runtime_spec = runtime.fetch("spec")
    targets = runtime_spec["targets"] || [runtime_spec.fetch("target")]
    supporting_targets = runtime_spec["supporting_targets"] || []
    effective_targets = targets + supporting_targets
    target_refs = effective_targets.map { |target| "#{target.fetch('kind')}://#{target.fetch('ref')}" }
    assert(target_refs.uniq.length == target_refs.length, "#{path}: runtime target scope contains duplicates")
    assert(target_refs.length.between?(1, 16), "#{path}: runtime target scope must contain 1..16 targets")
    primary = runtime_spec.fetch("target")
    business_refs = targets.map { |target| "#{target.fetch('kind')}://#{target.fetch('ref')}" }
    assert(business_refs.first == "#{primary.fetch('kind')}://#{primary.fetch('ref')}", "#{path}: runtime primary target must be the first business scope item")

    runtime_nodes = runtime_spec["nodes"] || []
    node_ids = runtime_nodes.map { |node| node["id"] }
    assert(node_ids.compact.uniq.length == runtime_nodes.length, "#{path}: runtime node ids must be present and unique")
    mappings = runtime_nodes.select { |node| %w[document.extract@1 knowledge.entity-map@1 knowledge.relation-map@1].include?(node["operator_ref"]) }
    mapped_targets = mappings.map { |node| node.dig("config", "target_schema_ref") }
    assert((target_refs - mapped_targets).empty?, "#{path}: runtime targets without mapping nodes #{(target_refs - mapped_targets).join(', ')}")
    assert((mapped_targets - target_refs).empty?, "#{path}: runtime mapping nodes escape target scope #{(mapped_targets - target_refs).join(', ')}")

    (runtime_spec["edges"] || []).each do |edge|
      assert(node_ids.include?(edge.dig("from", "node")), "#{path}: runtime edge #{edge['id']} has unknown source node")
      assert(node_ids.include?(edge.dig("to", "node")), "#{path}: runtime edge #{edge['id']} has unknown target node")
    end
    sinks = runtime_nodes.select { |node| node["operator_ref"] == "sink.graph-upsert@1" }
    assert(sinks.length == 1 && sinks.first.dig("config", "human_confirm") == true, "#{path}: runtime definition requires one human-confirmed graph sink")
  end
end

def validate_semantic_refs(solution_dir)
  contract = load_yaml(ROOT / "domains/economic-monitoring/contracts/public-0.2.yaml")
  exports = contract.dig("spec", "exports") || {}
  exported = {
    "logic" => exports["logic"] || [],
    "policy" => exports["policies"] || [],
    "action" => exports["actions"] || [],
    "relation" => exports["relations"] || []
  }

  paths = Dir.glob((solution_dir / "**/*.yaml").to_s)
  refs = paths.flat_map { |path| collect_strings(load_yaml(Pathname.new(path))) }
    .map { |value| value.match(/\A(logic|policy|action|relation):\/\/([^@]+)(?:@.+)?\z/) }
    .compact

  refs.each do |match|
    kind = match[1]
    id = match[2]
    assert(exported.fetch(kind).include?(id), "#{solution_dir}: #{kind}://#{id} is not exported by the domain contract")
  end
end

def load_jsonl(path)
  records = []
  path.each_line.with_index(1) do |line, index|
    next if line.strip.empty?
    records << JSON.parse(line)
  rescue JSON::ParserError => e
    raise "#{path}:#{index}: invalid JSONL: #{e.message}"
  end
  records
end

def validate_analysis_store(solution_dir, manifest)
  manifest_path = solution_dir / "samples/evidence-manifest.yaml"
  analysis = manifest.dig("spec", "analysis") || {}
  database = analysis.fetch("backend")
  assert(database == "supabase", "#{manifest_path}: expected Supabase")
  builder_ref = analysis.fetch("builder").sub(/@[^@]+\z/, "")
  builder_version = analysis.fetch("builder").split("@").last
  assert((solution_dir / builder_ref).cleanpath.file?, "#{manifest_path}: missing analysis builder #{builder_ref}")
  assert((solution_dir / analysis.fetch("queries")).file?, "#{manifest_path}: missing analysis queries")
  assert(analysis["data_classification"] == "restricted_local", "#{manifest_path}: analysis data must be restricted_local")
  assert(analysis["distributable"] == false, "#{manifest_path}: analysis data must not be distributable")

  # Keep the executable fixed even if the manifest is edited.
  builder = ROOT / "scripts/build_sample_analysis_store.py"
  assert((solution_dir / builder_ref).cleanpath == builder, "#{manifest_path}: unexpected analysis builder")
  exports = analysis.fetch("exports")
  receipt = Dir.mktmpdir("futian-analysis-") do |tmp|
    generated = Pathname.new(tmp) / "exports"
    stdout, _, status = Open3.capture3(
      "go", "run", "./scripts/testdata/withsupabase", "python3", builder.to_s,
      (solution_dir / "samples/extracted/runs").to_s, generated.to_s, chdir: (ROOT.parent / "core").to_s
    )
    assert(status.success?, "#{manifest_path}: isolated Supabase analysis failed. Check local prerequisites and inputs.")
    exports.each do |export|
      path = solution_dir / export.fetch("path")
      assert(path.file?, "#{manifest_path}: missing analysis export #{path.basename}")
      assert(CSV.read(path) == CSV.read(generated / path.basename), "#{path.basename}: rebuilt data differs")
    end
    JSON.parse(stdout)
  end
  assert(receipt.fetch("backend") == database, "#{database}: incorrect backend")
  assert(receipt.fetch("verified_keys") == 8, "#{database}: expected eight validated foreign keys")
  metadata = receipt.fetch("metadata")
  assert(metadata["data_classification"] == "restricted_local", "#{database}: invalid data classification")
  assert(metadata["distributable"] == "false", "#{database}: database must not be distributable")
  assert(metadata["builder_version"] == builder_version, "#{database}: builder version mismatch")
  counts = receipt.fetch("counts")

  extraction = manifest.dig("spec", "extraction") || {}
  run_dirs = (extraction["tracked_full_runs"] || []).map { |relative| solution_dir / relative }
  expected = {
    "extraction_run" => run_dirs.length,
    "source" => run_dirs.sum { |dir| load_jsonl(dir / "source-manifest.jsonl").length },
    "pdf_page" => run_dirs.sum { |dir| load_jsonl(dir / "pdf-pages.jsonl").length },
    "docx_paragraph" => run_dirs.sum { |dir| load_jsonl(dir / "docx-paragraphs.jsonl").length },
    "docx_table" => run_dirs.sum { |dir| load_jsonl(dir / "docx-tables.jsonl").length },
    "indicator_candidate" => run_dirs.sum { |dir| load_jsonl(dir / "indicator-candidates.jsonl").length },
    "industry_candidate" => run_dirs.sum { |dir| load_jsonl(dir / "industry-performance-candidates.jsonl").length }
  }
  expected.each do |table, count|
    actual = counts.fetch(table)
    assert(actual == count, "#{database}: #{table} expected #{count}, found #{actual}")
  end

  expected_indicator_cells = run_dirs.sum do |dir|
    load_jsonl(dir / "indicator-candidates.jsonl").sum { |row| row.fetch("value_cells_raw").length }
  end
  expected_industry_cells = run_dirs.sum do |dir|
    load_jsonl(dir / "industry-performance-candidates.jsonl").sum { |row| row.fetch("value_cells_raw").length }
  end
  assert(counts.fetch("indicator_candidate_cell") == expected_indicator_cells, "#{database}: indicator cell count mismatch")
  assert(counts.fetch("industry_candidate_cell") == expected_industry_cells, "#{database}: industry cell count mismatch")

  exports.each do |export|
    path = solution_dir / export.fetch("path")
    assert(path.file?, "#{manifest_path}: missing analysis export #{path}")
    rows = CSV.read(path, headers: true)
    assert(rows.length == export.fetch("row_count"), "#{path}: expected #{export['row_count']} rows, found #{rows.length}")
  end

  latest_indicator_count = counts.fetch("latest_indicator_candidate")
  latest_indicator_value_count = counts.fetch("latest_indicator_value_cell")
  latest_industry_count = counts.fetch("latest_industry_candidate")
  indicator_export = exports.find { |item| item["path"].end_with?("latest-indicator-candidates.csv") }
  value_export = exports.find { |item| item["path"].end_with?("latest-indicator-values-long.csv") }
  industry_export = exports.find { |item| item["path"].end_with?("latest-industry-candidates.csv") }
  assert(indicator_export && value_export && industry_export, "#{manifest_path}: required analysis exports are incomplete")
  assert(latest_indicator_count == indicator_export.fetch("row_count"), "#{database}: latest indicator view/export mismatch")
  assert(latest_indicator_value_count == value_export.fetch("row_count"), "#{database}: latest indicator value view/export mismatch")
  assert(latest_industry_count == industry_export.fetch("row_count"), "#{database}: latest industry view/export mismatch")
end

def validate_evidence_samples(solution_dir)
  manifest_path = solution_dir / "samples/evidence-manifest.yaml"
  manifest = load_yaml(manifest_path)
  samples = manifest.dig("spec", "samples") || []
  local_paths = samples.map { |sample| solution_dir / sample.fetch("local_path") }

  if local_paths.any?(&:exist?)
    samples.each do |sample|
      path = solution_dir / sample.fetch("local_path")
      assert(path.file?, "#{manifest_path}: missing local evidence #{path}")
      assert(path.size == sample.fetch("bytes"), "#{manifest_path}: size mismatch for #{path}")
      digest = Digest::SHA256.file(path).hexdigest
      assert(digest == sample.fetch("sha256"), "#{manifest_path}: sha256 mismatch for #{path}")
    end
  else
    warn "local evidence not present; skipped restricted source hash checks"
  end

  extraction = manifest.dig("spec", "extraction") || {}
  extractor_ref = extraction.fetch("extractor").sub(/@[^@]+\z/, "")
  assert((solution_dir / extractor_ref).cleanpath.file?, "#{manifest_path}: missing extractor #{extractor_ref}")

  summary_path = solution_dir / extraction.fetch("tracked_summary")
  summary = JSON.parse(summary_path.read)
  assert(summary["data_classification"] == "sanitized", "#{summary_path}: summary must be sanitized")

  schema_path = solution_dir / extraction.fetch("tracked_schema_snapshot")
  schema_rows = load_jsonl(schema_path)
  assert(schema_rows.length == 39, "#{schema_path}: expected 39 rows, found #{schema_rows.length}")
  assert(schema_rows.map { |row| row["sequence"] } == (1..39).to_a, "#{schema_path}: indicator sequence must be 1..39")
  assert(schema_rows.all? { |row| row["data_classification"] == "sanitized" }, "#{schema_path}: all rows must be sanitized")
  forbidden_keys = %w[value value_cells_raw total growth_rate pulling_coefficient]
  assert(schema_rows.none? { |row| (row.keys & forbidden_keys).any? }, "#{schema_path}: numeric fact fields are forbidden")

  observations = load_jsonl(solution_dir / "samples/extracted/year-edition-observations.jsonl")
  assert(observations.all? { |row| row["data_classification"] == "sanitized" }, "year edition observations must be sanitized")

  latest_run_dir = solution_dir / extraction.fetch("latest_run")
  if latest_run_dir.directory?
    run = JSON.parse((latest_run_dir / "run.json").read)
    metrics = JSON.parse((latest_run_dir / "metrics.json").read)
    assert(run["run_id"] == summary["run_id"], "#{summary_path}: latest run id mismatch")
    assert(run["extractor_version"] == summary["extractor_version"], "#{summary_path}: extractor version mismatch")
    assert(metrics == summary["metrics"], "#{summary_path}: tracked metrics differ from local latest run")
  end

  if PORTABLE
    analysis = manifest.fetch("spec").fetch("analysis")
    assert(analysis["data_classification"] == "restricted_local" && analysis["distributable"] == false,
           "#{manifest_path}: analysis outputs must stay local")
    warn "portable check: full runs and restricted analysis store are excluded"
    return
  end

  expected_files = %w[
    source-manifest.jsonl
    pdf-pages.jsonl
    docx-paragraphs.jsonl
    docx-tables.jsonl
    indicator-candidates.jsonl
    industry-performance-candidates.jsonl
    metrics.json
    run.json
    decisions.md
  ]
  (extraction["tracked_full_runs"] || []).each do |relative|
    run_dir = solution_dir / relative
    assert(run_dir.directory?, "#{manifest_path}: missing tracked full run #{relative}")
    expected_files.each do |file_name|
      assert((run_dir / file_name).file?, "#{run_dir}: missing #{file_name}")
    end

    metrics = JSON.parse((run_dir / "metrics.json").read)
    line_counts = {
      "source_count" => load_jsonl(run_dir / "source-manifest.jsonl").length,
      "pdf_page_count" => load_jsonl(run_dir / "pdf-pages.jsonl").length,
      "docx_paragraph_count" => load_jsonl(run_dir / "docx-paragraphs.jsonl").length,
      "docx_table_count" => load_jsonl(run_dir / "docx-tables.jsonl").length,
      "indicator_candidate_count" => load_jsonl(run_dir / "indicator-candidates.jsonl").length,
      "industry_candidate_count" => load_jsonl(run_dir / "industry-performance-candidates.jsonl").length
    }
    line_counts.each do |metric, count|
      assert(metrics[metric] == count, "#{run_dir}: #{metric} is #{metrics[metric]}, actual JSONL count is #{count}")
    end
  end


  validate_analysis_store(solution_dir, manifest)
end

yaml_files = Dir.glob((ROOT / "{catalog.yaml,domains/**/*.yaml,solutions/**/*.yaml,templates/**/*.yaml}").to_s)
yaml_files.each { |path| load_yaml(Pathname.new(path)) }

solution_dirs = Dir.glob((ROOT / "solutions/*/solution.yaml").to_s).map { |path| Pathname.new(path).dirname }
solution_dirs.each do |solution_dir|
  manifest_path = solution_dir / "solution.yaml"
  manifest = load_yaml(manifest_path)
  validate_manifest_shape(manifest_path, manifest)
  validate_local_paths(solution_dir, manifest)
  validate_lock(solution_dir, manifest)
  validate_runtime_projection(solution_dir, manifest)
end

validate_indicator_set(ROOT / "domains/economic-monitoring/indicator-sets/standard-2025-39.yaml")
validate_year_editions(ROOT / "solutions/futian-economic-analysis/mappings/year-editions.yaml")
validate_indicator_set_refs(ROOT / "solutions/futian-economic-analysis")
validate_suite(ROOT / "solutions/futian-economic-analysis")
validate_semantic_refs(ROOT / "solutions/futian-economic-analysis")
validate_evidence_samples(ROOT / "solutions/futian-economic-analysis")
validate_tool_contracts(ROOT / "solutions/futian-economic-analysis", load_yaml(ROOT / "solutions/futian-economic-analysis/solution.yaml"))
validate_orchestrations(ROOT / "solutions/futian-economic-analysis", load_yaml(ROOT / "solutions/futian-economic-analysis/solution.yaml"))

puts "validated #{yaml_files.length} YAML files and #{solution_dirs.length} solution manifest(s)"
