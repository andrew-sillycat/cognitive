"""Fixed runtime context roles shared by all industries."""

from enum import Enum


class ContextType(str, Enum):
    CASE = "case"
    JOURNEY = "journey"
    TOOL = "tool"
    RULE_POLICY = "rule_policy"
    WORKFLOW = "workflow"
    KNOWLEDGE = "knowledge"
    MEMORY = "memory"
    GLOSSARY = "glossary"
    RESPONSE = "response"


CONTEXT_TYPE_KEYS = tuple(item.value for item in ContextType)

__all__ = ["CONTEXT_TYPE_KEYS", "ContextType"]
