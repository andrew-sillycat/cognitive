#!/usr/bin/env ruby
# frozen_string_literal: true

require "cgi"
require "digest"
require "fileutils"
require "json"
require "open3"
require "pathname"
require "time"

SYSTEM_FILES = /\A(公文表单|历程信息|抄送历程|转办处理表)(?:_1)?\./

source_root = File.expand_path(ARGV[0] || "../EventRouting/验证数据集")
output_root = File.expand_path(ARGV[1] || "validation/event-routing/generated")
limit = Integer(ARGV[2] || "10")
abort "source directory not found: #{source_root}" unless Dir.exist?(source_root)
FileUtils.mkdir_p(output_root)

def ofd_text(path)
  listing, error, status = Open3.capture3("unzip", "-Z1", path)
  raise "cannot list OFD #{path}: #{error}" unless status.success?

  pages = listing.lines.map(&:strip).grep(%r{/Pages/[^/]+/Content\.xml\z})
  raise "OFD has no page content: #{path}" if pages.empty?
  bytes = pages.map do |page|
    content, page_error, page_status = Open3.capture3("unzip", "-p", path, page)
    raise "cannot read #{page} in #{path}: #{page_error}" unless page_status.success?
    content
  end.join("\n")

  bytes.force_encoding("UTF-8").scan(/<ofd:TextCode\b[^>]*>(.*?)<\/ofd:TextCode>/m)
    .flatten.map { |text| CGI.unescapeHTML(text).gsub(/[\u3000\s]+/, " ").strip }
    .reject(&:empty?)
end

def after_label(lines, label)
  index = lines.index { |line| line.include?(label) }
  return nil unless index

  own_value = lines[index].split(label, 2)[1]&.sub(/\A[\s：:]+/, "")
  return own_value unless own_value.nil? || own_value.empty?

  lines[index + 1]
end

def between(lines, start_pattern, end_patterns)
  start = lines.index { |line| line.match?(start_pattern) }
  return nil unless start

  selected = lines[(start + 1)..]
  finish = selected.index { |line| end_patterns.any? { |pattern| line.match?(pattern) } }
  selected = selected.take(finish) if finish
  selected.join("\n").strip
end

case_dirs = Dir.children(source_root).sort
  .map { |name| File.join(source_root, name) }
  .select { |path| File.directory?(path) }

records = []
case_dirs.each do |case_dir|
  case_id = File.basename(case_dir)
  files = Dir.children(case_dir).sort.map { |name| File.join(case_dir, name) }
  unique = {}
  assets = files.each_with_object([]) do |path, result|
    next unless File.file?(path)
    sha256 = Digest::SHA256.file(path).hexdigest
    duplicate_of = unique[sha256]
    unique[sha256] ||= File.basename(path)
    name = File.basename(path)
    role = case name
           when /\A公文表单/ then "gold_form"
           when /\A历程信息/ then "route_history"
           when /\A抄送历程/ then "cc_history"
           when /\A转办处理表/ then "transfer_record"
           else "input_evidence"
           end
    result << {
      "asset_id" => "sha256:#{sha256}", "name" => name,
      "relative_path" => Pathname(path).relative_path_from(Pathname(source_root)).to_s,
      "media_type" => File.extname(name).delete_prefix(".").downcase,
      "role" => role, "duplicate_of" => duplicate_of
    }
  end

  form_asset = assets.find { |asset| asset["role"] == "gold_form" && asset["duplicate_of"].nil? }
  next unless form_asset

  begin
    lines = ofd_text(File.join(source_root, form_asset["relative_path"]))
  rescue StandardError => e
    warn e.message
    next
  end
  drafting = between(lines, /拟办意见：/, [/拟呈.+阅示/, /妥否.+核示/, /\A已核/])
  records << {
    "schema_version" => "event-routing-case/1.0",
    "case_id" => case_id,
    "source" => { "dataset" => "EventRouting/验证数据集", "bundle_id" => case_id },
    "input" => {
      "sender" => after_label(lines, "来文单位"),
      "title" => after_label(lines, "文件标题"),
      "urgency" => after_label(lines, "紧急程度"),
      "document_type" => after_label(lines, "公文类型"),
      "evidence_asset_ids" => assets.select { |a| a["role"] == "input_evidence" && a["duplicate_of"].nil? }.map { |a| a["asset_id"] }
    },
    "expected" => {
      "drafting_opinion" => drafting,
      "handling_deadline" => after_label(lines, "办理时限"),
      "gold_source_asset_id" => form_asset["asset_id"],
      "full_form_text" => lines.join("\n")
    },
    "assets" => assets,
    "quality" => {
      "gold_status" => drafting.to_s.empty? ? "needs_review" : "silver",
      "issues" => drafting.to_s.empty? ? ["DRAFTING_OPINION_NOT_SEGMENTED"] : []
    },
    "split" => nil
  }
  break if records.length >= limit
end

jsonl_path = File.join(output_root, "cases.jsonl")
File.write(jsonl_path, records.map { |record| JSON.generate(record) }.join("\n") + "\n")
summary = {
  "schema_version" => "event-routing-extraction-report/1.0",
  "source_root" => source_root,
  "discovered_case_count" => case_dirs.length,
  "extracted_case_count" => records.length,
  "gold_status_counts" => records.group_by { |r| r.dig("quality", "gold_status") }.transform_values(&:length),
  "generated_at" => Time.now.utc.iso8601
}
File.write(File.join(output_root, "report.json"), JSON.pretty_generate(summary) + "\n")
puts JSON.pretty_generate(summary)
