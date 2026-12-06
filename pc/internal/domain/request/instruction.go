package request

import (
	"strings"
	"unicode/utf8"
)

// maxInstructionLength は指示文の文字数の上限（設計書の文字数の上限の指示文 4000）。
const maxInstructionLength = 4000

// ValidateInstruction は、直す指示文が、前後の空白を除いて1文字以上4000文字以下かを確かめる。
// 記録を読む前に入力だけで決まる検査をするために使う（設計書の検査順は、項目が依頼の有無より先）。
func ValidateInstruction(instruction string) error {
	_, err := normalizeInstruction(instruction)

	return err
}

// CheckInstructionEditable は、指示文を直せる状態か（待ちか）を確かめる。待ちでなければ ErrInvalidTransition を返す
// （設計書の「指示文の直しは、待ちの依頼だけに、revisionが一致する場合に限って行う」）。
func (r *Request) CheckInstructionEditable() error {
	if r.state != StateWaiting {
		return ErrInvalidTransition
	}

	return nil
}

// EditInstruction は、待ちの依頼の指示文の写しを、前後の空白を除いた instruction に置き換え、版を1つ上げる
// （設計書の「待ちの依頼を並べ替える・指示文を直す・AIを変える」の op=edit_instruction）。テンプレートは変えない。
// 待ちでなければ ErrInvalidTransition、指示文が空か4000文字を超えれば ErrInvalidInstruction を返し、どちらも変えない。
func (r *Request) EditInstruction(instruction string) error {
	if err := r.CheckInstructionEditable(); err != nil {
		return err
	}

	normalized, err := normalizeInstruction(instruction)
	if err != nil {
		return err
	}

	r.instruction = normalized
	r.revision++

	return nil
}

// normalizeInstruction は、指示文の前後の空白を除き、1文字以上4000文字以下かを確かめる
// （設計書の文字数の上限は、前後の空白を除いた文字数をコードポイントで数える）。
func normalizeInstruction(instruction string) (string, error) {
	instruction = strings.TrimSpace(instruction)
	if instruction == "" || utf8.RuneCountInString(instruction) > maxInstructionLength {
		return "", ErrInvalidInstruction
	}

	return instruction, nil
}
