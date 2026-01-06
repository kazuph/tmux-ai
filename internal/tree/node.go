package tree

import (
	"github.com/kazuph/tmux-ai/internal/model"
)

// NodeType represents the type of tree node
type NodeType int

const (
	NodeTypeSession NodeType = iota
	NodeTypeWindow
	NodeTypePane
)

// Node represents a node in the tree
type Node struct {
	Type     NodeType
	Session  *model.Session
	Window   *model.Window
	Pane     *model.Pane
	Children []*Node
	Parent   *Node
	Expanded bool
	Depth    int
}

// FlatNode represents a flattened node for navigation
type FlatNode struct {
	Node  *Node
	Index int
}

// BuildTree constructs a tree from sessions
func BuildTree(sessions []model.Session) *Node {
	root := &Node{
		Type:     NodeTypeSession,
		Expanded: true,
		Depth:    -1,
		Children: make([]*Node, 0, len(sessions)),
	}

	for i := range sessions {
		sessionNode := &Node{
			Type:     NodeTypeSession,
			Session:  &sessions[i],
			Parent:   root,
			Expanded: true,
			Depth:    0,
			Children: make([]*Node, 0, len(sessions[i].Windows)),
		}

		for j := range sessions[i].Windows {
			windowNode := &Node{
				Type:     NodeTypeWindow,
				Window:   &sessions[i].Windows[j],
				Parent:   sessionNode,
				Expanded: true,
				Depth:    1,
				Children: make([]*Node, 0, len(sessions[i].Windows[j].Panes)),
			}

			for k := range sessions[i].Windows[j].Panes {
				paneNode := &Node{
					Type:   NodeTypePane,
					Pane:   &sessions[i].Windows[j].Panes[k],
					Parent: windowNode,
					Depth:  2,
				}
				windowNode.Children = append(windowNode.Children, paneNode)
			}

			sessionNode.Children = append(sessionNode.Children, windowNode)
		}

		root.Children = append(root.Children, sessionNode)
	}

	return root
}

// Flatten returns a flat list of visible nodes for navigation
func Flatten(root *Node) []FlatNode {
	var result []FlatNode
	flattenRecursive(root, &result)
	return result
}

func flattenRecursive(node *Node, result *[]FlatNode) {
	// Skip the virtual root node
	if node.Depth >= 0 {
		*result = append(*result, FlatNode{Node: node, Index: len(*result)})
	}

	if node.Expanded {
		for _, child := range node.Children {
			flattenRecursive(child, result)
		}
	}
}

// Toggle expands or collapses a node
func (n *Node) Toggle() {
	if len(n.Children) > 0 {
		n.Expanded = !n.Expanded
	}
}

// Expand expands a node
func (n *Node) Expand() {
	if len(n.Children) > 0 {
		n.Expanded = true
	}
}

// Collapse collapses a node
func (n *Node) Collapse() {
	if len(n.Children) > 0 {
		n.Expanded = false
	}
}

// HasChildren returns true if the node has children
func (n *Node) HasChildren() bool {
	return len(n.Children) > 0
}

// IsExpanded returns true if the node is expanded
func (n *Node) IsExpanded() bool {
	return n.Expanded
}
